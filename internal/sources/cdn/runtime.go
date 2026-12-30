// Code generated from the OpenAPI spec. DO NOT EDIT.

package cdn

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/term"
)

type operation struct {
	ID, Method, Path, Summary string
	Tags                      []string
	HasBody, BodyRequired     bool
	MediaTypes                []string // declared for the body
	Body                      string   // key in bodies
	Params                    []param
}

type param struct {
	Name, In, Usage string
	Type            string // "" or string, bool, int, number, array, file; "" in a body is JSON
	Required        bool
	Style           string // set on arrays sent as one delimited value instead of repeated keys
	Enum            []string
}

var (
	pathParam  = regexp.MustCompile(`\{([^}]+)\}`)
	nonWord    = regexp.MustCompile(`[^a-z0-9]+`)
	unescape   = html.UnescapeString // spec strings are rendered HTML-escaped to stay valid Go
	delimiters = map[string]string{"form": ",", "spaceDelimited": " ", "pipeDelimited": "|"}
	verbs      = map[string]string{"index": "list", "store": "create", "show": "get", "destroy": "delete"}
)

func kebab(s string) string {
	return strings.Trim(nonWord.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// repeats reports whether every word of an operationId segment is in the tag:
// "load-balancers" repeats "Load Balancing".
// ponytail: words match on their first four letters; a wrong match that hides
// a command panics in TestCommandTree, use a real stemmer if that happens.
func repeats(segment, tag string) bool {
	stem := func(word string) string { return word[:min(len(word), 4)] }
	stems := map[string]bool{}
	for _, word := range strings.Split(kebab(tag), "-") {
		stems[stem(word)] = true
	}
	for _, word := range strings.Split(kebab(segment), "-") {
		if !stems[stem(word)] {
			return false
		}
	}
	return true
}

// commandPath groups by tag, as the SDKs do: "domains.index" tagged "Domain"
// is "domain list". Segments that repeat the tag are dropped, except the last.
func commandPath(tag, id string) []string {
	var path []string
	if tag != "default" { // the generator's tag for untagged operations
		path = append(path, kebab(tag))
	}
	parts := strings.Split(id, ".")
	last := len(parts) - 1
	for _, part := range parts[:last] {
		if tag == "default" || !repeats(part, tag) {
			path = append(path, kebab(part))
		}
	}
	name := kebab(parts[last])
	if verb, ok := verbs[name]; ok {
		name = verb
	}
	return append(path, name)
}

// Command returns the command tree of this source. authorize adds credentials to every request.
func Command(authorize func(*http.Request) error) *cobra.Command {
	// Any value turns colours off (no-color.org); the terminal libraries only accept true ones.
	if os.Getenv("NO_COLOR") != "" {
		_ = os.Setenv("NO_COLOR", "1")
	}
	root := group(sourceName, "Manage "+sourceName+" resources")
	root.PersistentFlags().StringP("output", "o", "table", "Output format: table, or json for every field")
	owner := map[*cobra.Command]string{}
	for _, op := range operations {
		op.Params = slices.Concat(op.Params, bodies[op.Body])
		for _, tag := range op.Tags {
			cmd := root
			for _, name := range commandPath(tag, op.ID) {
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
	}
	return root
}

func child(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	c := group(name, "Manage "+strings.ReplaceAll(name, "-", " "))
	parent.AddCommand(c)
	return c
}

// group prints its help. It is runnable so that cobra checks Args and an
// unknown subcommand fails instead of printing help with exit code 0.
func group(name, short string) *cobra.Command {
	return &cobra.Command{Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() }}
}

// flagNames returns one distinct flag per param, in order. A taken name is
// prefixed with the param's location: "id" in query and header gives --id and --header-id.
func (op operation) flagNames() []string {
	used := map[string]bool{"data": true, "help": true, "output": true, "yes": true}
	names := make([]string, len(op.Params))
	for i, p := range op.Params {
		name := kebab(p.Name)
		for used[name] {
			name = p.In + "-" + name
		}
		used[name] = true
		names[i] = name
	}
	return names
}

// jsonType is the Content-Type of a JSON body: application/json when declared,
// else the first declared +json type.
func (op operation) jsonType() string {
	found := ""
	for _, t := range op.MediaTypes {
		if t == "application/json" || strings.HasPrefix(t, "application/json;") {
			return t
		}
		if found == "" && strings.Contains(t, "+json") {
			found = t
		}
	}
	if found == "" {
		return "application/json"
	}
	return found
}

func (op operation) configure(cmd *cobra.Command, authorize func(*http.Request) error) {
	names := pathParam.FindAllStringSubmatch(op.Path, -1)
	for _, m := range names {
		cmd.Use += " <" + kebab(m[1]) + ">"
	}
	cmd.Short = op.Summary
	cmd.Args = cobra.ExactArgs(len(names))
	cmd.RunE = func(cmd *cobra.Command, args []string) error { return op.run(cmd, args, authorize) }
	cmd.ValidArgsFunction = op.completeArgs(authorize)

	flags := cmd.Flags()
	if op.isDelete() {
		flags.BoolP("yes", "y", false, "Do not ask for confirmation")
	}
	flagNames := op.flagNames()
	for i, p := range op.Params {
		name := flagNames[i]
		p.Usage = p.usage()
		switch p.Type {
		case "bool":
			if p.In == "body" {
				flags.Var(new(setting), name, p.Usage)
			} else {
				flags.Bool(name, false, p.Usage)
			}
		case "number":
			flags.Float64(name, 0, p.Usage)
		case "int":
			flags.Int64(name, 0, p.Usage)
		case "array":
			flags.StringArray(name, nil, p.Usage+" (repeatable)")
		case "file":
			flags.String(name, "", p.Usage+" (path to a file)")
		default:
			flags.String(name, "", p.Usage)
		}
		if p.Required && p.In != "body" { // --data can hold the body ones
			_ = cmd.MarkFlagRequired(name)
		}
		if values := p.values(); values != nil {
			_ = cmd.RegisterFlagCompletionFunc(name, cobra.FixedCompletions(values, cobra.ShellCompDirectiveNoFileComp))
		} else if p.Type != "file" {
			_ = cmd.RegisterFlagCompletionFunc(name, cobra.NoFileCompletions)
		}
	}
	if op.HasBody {
		flags.StringP("data", "d", "", "Whole JSON request body, @file, or @- for stdin; other flags override its fields")
	}
}

// setting is a boolean flag that takes a value, --enabled false: a body field is turned off as often as on.
type setting bool

func (s *setting) String() string { return strconv.FormatBool(bool(*s)) }
func (s *setting) Type() string   { return "true|false" }
func (s *setting) Set(v string) error {
	b, err := strconv.ParseBool(v)
	if err != nil {
		return errors.New("use true or false")
	}
	*s = setting(b)
	return nil
}

func (p param) values() []string {
	if p.Type == "bool" && p.In == "body" {
		return []string{"true", "false"}
	}
	return slices.DeleteFunc(slices.Clone(p.Enum), func(v string) bool { return v == "" })
}

// usage is the help line of a flag: what it is, what it takes and whether it must be set.
func (p param) usage() string {
	s := strings.ReplaceAll(p.Usage, "`", "") // pflag reads backquotes as the value's name
	if p.In != "body" {
		return s
	}
	if s == "" {
		s = label(p.Name)
	}
	if values := p.values(); values != nil {
		s += " (one of: " + strings.Join(values, ", ") + ")"
	}
	if p.Type == "" && p.Enum == nil {
		s += " (JSON)"
	}
	if p.Required {
		s += " (required)"
	}
	return s
}

// completeArgs suggests the names or IDs an argument can take, then the flags.
func (op operation) completeArgs(authorize func(*http.Request) error) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		const none = cobra.ShellCompDirectiveNoFileComp
		names := pathParam.FindAllStringSubmatchIndex(op.Path, -1)
		if len(args) >= len(names) {
			var flags []string
			for i, name := range op.flagNames() {
				if f := cmd.Flags().Lookup(name); !f.Changed && op.Params[i].In == "body" {
					flags = append(flags, "--"+name+"\t"+f.Usage)
				}
			}
			return flags, none
		}
		at := names[len(args)]
		name := op.Path[at[2]:at[3]]
		list, ok := listOf(strings.TrimSuffix(op.Path[:at[0]], "/"), name)
		path, err := fillPath(list.Path, args)
		if !ok || err != nil || authorize == nil {
			return nil, none
		}
		// ponytail: one page; typing more narrows it where the list has a search.
		query := url.Values{}
		for _, p := range list.Params {
			switch {
			case p.Name == "per_page":
				query.Set(p.Name, "100")
			case p.Name == "search" && toComplete != "":
				query.Set(p.Name, toComplete)
			}
		}
		if len(query) > 0 {
			path += "?" + query.Encode()
		}
		req, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, endpoint()+path, nil)
		if err != nil || authorize(req) != nil {
			return nil, none
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "vergecloud-cli")
		resp, err := httpClient(5 * time.Second).Do(req)
		if err != nil {
			return nil, none
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != http.StatusOK {
			return nil, none
		}
		v, _ := parse(raw)
		if obj, ok := v.(object); ok {
			v = obj.fields["data"]
		}
		rows, _ := v.([]any)
		var found []string
		for _, r := range rows {
			row, _ := r.(object)
			value := text("", row.fields[name])
			if value == "" {
				value = text("", row.fields["id"])
			}
			if value == "" || !strings.HasPrefix(value, toComplete) {
				continue
			}
			var about []string
			for _, k := range columns {
				if s := text(k, row.fields[k]); s != "" && s != value && len(about) < 3 {
					about = append(about, s)
				}
			}
			found = append(found, value+"\t"+strings.Join(about, ", "))
		}
		return found, none
	}
}

// listOf finds the operation listing the values of a path param: for one named
// after its resource the top-level list, so /ssl/{domain} takes its domains from
// /domains, else the one at the path before it.
func listOf(prefix, name string) (operation, bool) {
	get := func(path string) (operation, bool) {
		i := slices.IndexFunc(operations, func(o operation) bool {
			return o.Path == path && strings.EqualFold(o.Method, http.MethodGet)
		})
		if i < 0 {
			return operation{}, false
		}
		return operations[i], true
	}
	for _, o := range operations {
		if parent, ok := strings.CutSuffix(o.Path, "/{"+name+"}"); ok && name != "id" && !strings.Contains(parent, "{") {
			if list, ok := get(parent); ok {
				return list, true
			}
		}
	}
	return get(prefix)
}

// fillPath puts the arguments into the path params, in order.
func fillPath(path string, args []string) (string, error) {
	for _, a := range args {
		if a == "" || a == "." || a == ".." {
			return "", fmt.Errorf("invalid argument %q", a)
		}
	}
	i := -1
	return pathParam.ReplaceAllStringFunc(path, func(string) string {
		i++
		return url.PathEscape(args[i])
	}), nil
}

// endpoint is the API's base URL. VERGECLOUD_ENDPOINT replaces scheme and host, as in the Terraform provider.
func endpoint() string {
	base := os.Getenv("VERGECLOUD_ENDPOINT")
	if base == "" {
		base = strings.TrimSuffix(serverURL, contextPath)
	}
	return strings.TrimRight(base, "/") + contextPath
}

// Go forwards custom headers across hosts, so a redirect could leak credentials.
func httpClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

// jsonBody is --data with the fields given as flags set in it, nil without any of them.
func (op operation) jsonBody(cmd *cobra.Command) ([]byte, error) {
	var raw []byte
	hasData := cmd.Flags().Changed("data")
	if hasData {
		data, _ := cmd.Flags().GetString("data")
		var err error
		if raw, err = readData(cmd.InOrStdin(), data); err != nil {
			return nil, err
		}
		if !json.Valid(raw) {
			return nil, errors.New("--data is not valid JSON")
		}
	}
	fields := map[string]any{}
	var missing []string
	for i, name := range op.flagNames() {
		p, f := op.Params[i], cmd.Flags().Lookup(name)
		if p.In != "body" {
			continue
		}
		if !f.Changed {
			if p.Required {
				missing = append(missing, "\n  --"+name+"  "+f.Usage)
			}
			continue
		}
		switch value := f.Value.String(); p.Type {
		case "string":
			fields[p.Name] = value
		case "array":
			fields[p.Name] = f.Value.(pflag.SliceValue).GetSlice()
		default:
			if !json.Valid([]byte(value)) {
				return nil, fmt.Errorf("--%s is not valid JSON", name)
			}
			fields[p.Name] = json.RawMessage(value)
		}
	}
	switch {
	case hasData && len(fields) == 0:
		return raw, nil
	case hasData:
		var base map[string]json.RawMessage
		if err := json.Unmarshal(raw, &base); err != nil {
			return nil, errors.New("--data must be a JSON object to combine it with other flags")
		}
		for k, v := range base {
			if _, ok := fields[k]; !ok {
				fields[k] = v
			}
		}
	case len(missing) > 0 && (len(fields) > 0 || op.BodyRequired):
		return nil, errors.New("missing required flags:" + strings.Join(missing, "") + "\nOr pass the whole body with --data.")
	case len(fields) == 0:
		if op.BodyRequired || strings.EqualFold(op.Method, http.MethodPatch) {
			return nil, errors.New("nothing to send: set at least one field, see --help, or pass --data")
		}
		return nil, nil
	}
	return json.Marshal(fields)
}

func isTerminal(stream any) bool {
	f, ok := stream.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func (op operation) isDelete() bool { return strings.EqualFold(op.Method, http.MethodDelete) }

// confirm asks before a delete. Scripts have no terminal and are not asked.
func (op operation) confirm(cmd *cobra.Command, args []string) error {
	if yes, _ := cmd.Flags().GetBool("yes"); yes || !op.isDelete() ||
		!isTerminal(cmd.InOrStdin()) || !isTerminal(cmd.ErrOrStderr()) {
		return nil
	}
	question := multiline(strings.TrimSuffix(op.Summary, ".") + ": " + strings.Join(args, " "))
	_, _ = lipgloss.Fprint(cmd.ErrOrStderr(), red.Bold(true).Render("! "+question)+"\n  This cannot be undone. Continue? "+dim.Render("[y/N] "))
	answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if answer = strings.ToLower(strings.TrimSpace(answer)); answer != "y" && answer != "yes" {
		return errors.New("cancelled")
	}
	return nil
}

// spin shows progress on a terminal when a request is slow. The returned
// function clears it.
func spin(w io.Writer) func() {
	if !isTerminal(w) {
		return func() {}
	}
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
		for i := 0; ; i++ {
			select {
			case <-stop:
				if i > 1 {
					_, _ = io.WriteString(w, "\r\x1b[K")
				}
				return
			case <-tick.C:
				if i > 0 {
					_, _ = lipgloss.Fprint(w, "\r"+brand.Render(string(frames[i%len(frames)]))+dim.Render(" Loading"))
				}
			}
		}
	}()
	return func() { close(stop); <-stopped }
}

func (op operation) run(cmd *cobra.Command, args []string, authorize func(*http.Request) error) error {
	cmd.SilenceUsage = true
	format, _ := cmd.Flags().GetString("output")
	if format != "table" && format != "json" {
		return fmt.Errorf("invalid --output %q: use table or json", format)
	}

	path, err := fillPath(op.Path, args)
	if err != nil {
		return err
	}

	query, header := url.Values{}, http.Header{}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	hasForm := false
	flagNames := op.flagNames()
	for i, p := range op.Params {
		f := cmd.Flags().Lookup(flagNames[i])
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
			if p.Style != "" {
				values = []string{strings.Join(values, delimiters[p.Style])}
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
	if op.HasBody {
		raw, err := op.jsonBody(cmd)
		if err != nil {
			return err
		}
		if raw != nil {
			contentType = op.jsonType()
			body.Write(raw)
		}
	}

	target := endpoint() + path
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
	if err := op.confirm(cmd, args); err != nil {
		return err
	}
	if err := authorize(req); err != nil {
		return err
	}

	// ponytail: one fixed limit for the whole request; add a --timeout flag if large files need more.
	client := httpClient(5 * time.Minute)
	done := spin(cmd.ErrOrStderr())
	resp, err := client.Do(req)
	if err != nil {
		done()
		return err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	done()
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		if format == "json" {
			return fmt.Errorf("API error (status %d): %s", resp.StatusCode, multiline(string(out)))
		}
		return apiError(resp.StatusCode, out)
	}
	return op.print(cmd, format, out)
}

func (op operation) print(cmd *cobra.Command, format string, out []byte) error {
	w := cmd.OutOrStdout()
	if format == "json" {
		var pretty bytes.Buffer
		if json.Indent(&pretty, out, "", "  ") == nil {
			pretty.WriteByte('\n')
			out = pretty.Bytes()
		}
		_, err := w.Write(out)
		return err
	}
	var v any
	if len(bytes.TrimSpace(out)) > 0 {
		var err error
		if v, err = parse(out); err != nil {
			_, err = w.Write(out) // not JSON, such as an exported file
			return err
		}
	}
	p := newPrinter(w)
	p.response(v, op.rowKey(v), cmd.Flags().Lookup("page") != nil)
	_, err := lipgloss.Fprint(w, p.String())
	return err
}

// rowKey is the field that other commands take to address a row of this list:
// /domains/{domain} makes it "domain" for /domains. The default is "id".
func (op operation) rowKey(v any) string {
	if obj, ok := v.(object); ok {
		v = obj.fields["data"]
	}
	list, _ := v.([]any)
	if len(list) == 0 {
		return "id"
	}
	row, _ := list[0].(object)
	for _, o := range operations {
		rest, ok := strings.CutPrefix(o.Path, strings.TrimRight(op.Path, "/")+"/{")
		name, isParam := strings.CutSuffix(rest, "}")
		if ok && isParam && !empty(row.fields[name]) {
			return name
		}
	}
	return "id"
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
