// Code generated from the OpenAPI spec. DO NOT EDIT.

package cdn

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type operation struct {
	ID, Method, Path, Summary string
	HasBody, BodyRequired     bool
	Params                    []param
}

type param struct {
	Name, In, Usage string
	Type            string // "", bool, int, array or file
	Required        bool
	Join            bool // comma-join array values instead of repeating the key
}

var (
	pathParam = regexp.MustCompile(`\{([^}]+)\}`)
	nonWord   = regexp.MustCompile(`[^a-z0-9]+`)
	verbs     = map[string]string{"index": "list", "store": "create", "show": "get", "destroy": "delete"}
)

func kebab(s string) string {
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// Command returns the command tree of this source: operationId "a.b.index"
// becomes "a b list". authorize adds credentials to every request.
func Command(authorize func(*http.Request) error) *cobra.Command {
	root := &cobra.Command{Use: sourceName, Short: "Manage " + sourceName + " resources"}
	owner := map[*cobra.Command]string{}
	for _, op := range operations {
		cmd := root
		parts := strings.Split(op.ID, ".")
		for i, part := range parts {
			name := kebab(part)
			if verb, ok := verbs[name]; ok && i == len(parts)-1 {
				name = verb
			}
			cmd = child(cmd, name)
		}
		if id, ok := owner[cmd]; ok {
			if id == op.ID {
				continue // An operation with several tags is listed once per tag.
			}
			panic(fmt.Sprintf("operations %q and %q map to the same command %q", id, op.ID, cmd.CommandPath()))
		}
		owner[cmd] = op.ID
		op.configure(cmd, authorize)
	}
	return root
}

func child(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	c := &cobra.Command{Use: name, Short: "Manage " + name}
	parent.AddCommand(c)
	return c
}

func (op operation) configure(cmd *cobra.Command, authorize func(*http.Request) error) {
	names := pathParam.FindAllStringSubmatch(op.Path, -1)
	for _, m := range names {
		cmd.Use += " <" + kebab(m[1]) + ">"
	}
	cmd.Short = op.Summary
	cmd.Args = cobra.ExactArgs(len(names))
	cmd.RunE = func(cmd *cobra.Command, args []string) error { return op.run(cmd, args, authorize) }

	flags := cmd.Flags()
	for _, p := range op.Params {
		name := kebab(p.Name)
		switch p.Type {
		case "bool":
			flags.Bool(name, false, p.Usage)
		case "int":
			flags.Int64(name, 0, p.Usage)
		case "array":
			flags.StringArray(name, nil, p.Usage+" (repeatable)")
		case "file":
			flags.String(name, "", p.Usage+" (path to a file)")
		default:
			flags.String(name, "", p.Usage)
		}
		if p.Required {
			_ = cmd.MarkFlagRequired(name)
		}
	}
	// ponytail: JSON bodies are passed whole; add per-property flags if users ask.
	if op.HasBody {
		flags.StringP("data", "d", "", "JSON request body, @file, or @- for stdin")
		if op.BodyRequired {
			_ = cmd.MarkFlagRequired("data")
		}
	}
}

func (op operation) run(cmd *cobra.Command, args []string, authorize func(*http.Request) error) error {
	cmd.SilenceUsage = true

	endpoint := os.Getenv("VERGECLOUD_ENDPOINT") // scheme and host, as in the Terraform provider
	if endpoint == "" {
		endpoint = strings.TrimSuffix(serverURL, contextPath)
	}

	for _, a := range args {
		if a == "" || a == "." || a == ".." {
			return fmt.Errorf("invalid argument %q", a)
		}
	}
	i := -1
	path := pathParam.ReplaceAllStringFunc(op.Path, func(string) string {
		i++
		return url.PathEscape(args[i])
	})

	query, header := url.Values{}, http.Header{}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	hasForm := false
	for _, p := range op.Params {
		f := cmd.Flags().Lookup(kebab(p.Name))
		if !f.Changed {
			continue
		}
		value := f.Value.String()
		switch p.In {
		case "query":
			if p.Type != "array" {
				query.Set(p.Name, value)
				continue
			}
			values := f.Value.(pflag.SliceValue).GetSlice()
			if p.Join {
				values = []string{strings.Join(values, ",")}
			}
			query[p.Name] = values
		case "header":
			header.Set(p.Name, value)
		case "form":
			// ponytail: forms are always multipart; add urlencoded when a spec needs it.
			hasForm = true
			if err := writeField(form, p, value); err != nil {
				return err
			}
		}
	}
	if err := form.Close(); err != nil {
		return err
	}

	contentType := ""
	if hasForm {
		contentType = form.FormDataContentType()
	} else {
		body.Reset()
	}
	if op.HasBody && cmd.Flags().Changed("data") {
		data, _ := cmd.Flags().GetString("data")
		raw, err := readData(cmd.InOrStdin(), data)
		if err != nil {
			return err
		}
		if !json.Valid(raw) {
			return errors.New("--data is not valid JSON")
		}
		contentType = "application/json"
		body.Write(raw)
	}

	target := strings.TrimRight(endpoint, "/") + contextPath + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(cmd.Context(), strings.ToUpper(op.Method), target, &body)
	if err != nil {
		return err
	}
	req.Header = header
	req.Header.Set("Accept", "application/json, */*;q=0.8")
	req.Header.Set("User-Agent", "vergecloud-cli")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if err := authorize(req); err != nil {
		return err
	}

	// Go forwards custom headers across hosts, so a redirect could leak credentials.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, out)
	}

	var pretty bytes.Buffer
	if json.Indent(&pretty, out, "", "  ") == nil {
		pretty.WriteByte('\n')
		out = pretty.Bytes()
	}
	_, err = cmd.OutOrStdout().Write(out)
	return err
}

func writeField(form *multipart.Writer, p param, value string) error {
	if p.Type != "file" {
		return form.WriteField(p.Name, value)
	}
	content, err := os.ReadFile(value)
	if err != nil {
		return err
	}
	part, err := form.CreateFormFile(p.Name, filepath.Base(value))
	if err != nil {
		return err
	}
	_, err = part.Write(content)
	return err
}

func readData(stdin io.Reader, data string) ([]byte, error) {
	if data == "@-" {
		return io.ReadAll(stdin)
	}
	if file, ok := strings.CutPrefix(data, "@"); ok {
		return os.ReadFile(file)
	}
	return []byte(data), nil
}
