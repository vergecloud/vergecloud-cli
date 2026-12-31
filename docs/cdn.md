<!-- Code generated from the OpenAPI spec. DO NOT EDIT. -->

# vergecloud cdn

Manage cdn resources.

Every command also accepts:

```text
  -o, --output string   Output format: table, or json for every field (default "table")
```

## vergecloud cdn acceleration

Manage acceleration

### vergecloud cdn acceleration get

Get the content of acceleration settings

```text
vergecloud cdn acceleration get <domain>
```

### vergecloud cdn acceleration image-resize

Manage image resize

### vergecloud cdn acceleration image-resize get

Get the content of image resize settings

```text
vergecloud cdn acceleration image-resize get <domain>
```

### vergecloud cdn acceleration image-resize update

Update the content of image resize settings

```text
vergecloud cdn acceleration image-resize update <domain> [flags]

  -d, --data string         Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --height-by string    Height by
      --mode string         Whether needs to preserve aspect ratio based on the short/long side of the image (after transforming) (one of: freely, short-side, long-side)
      --mode-by string      Name of the variable for overriding 'mode' in query string. Acceptable values for that variable are 'f', 's', and 'l'
      --quality-by string   Name of the variable for setting image quality in query string. Value should be between 1 and 100
      --status string       Status (one of: on, off)
      --width-by string     Width by
```

### vergecloud cdn acceleration update

Update the content of acceleration settings

```text
vergecloud cdn acceleration update <domain> [flags]

  -d, --data string              Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --extensions stringArray   Extensions (one of: css, gif, jpeg, js, png) (repeatable)
      --status string            Status (one of: on, off)
```

## vergecloud cdn account-firewall

Manage account firewall

### vergecloud cdn account-firewall firewall-rules

Manage firewall rules

### vergecloud cdn account-firewall firewall-rules add-domains

Attach domains to an account-level firewall rule

```text
vergecloud cdn account-firewall firewall-rules add-domains <accountfirewallrule> [flags]

  -d, --data string              Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain-ids stringArray   List of domain IDs to attach to or detach from the account-level firewall rule. (required) (repeatable)
```

### vergecloud cdn account-firewall firewall-rules create

Create new account-level firewall rule

```text
vergecloud cdn account-firewall firewall-rules create [flags]

      --action string                  Action (one of: allow, deny, bypass, challenge) (required)
      --action-details string          Action details (JSON)
  -d, --data string                    Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain-ids stringArray         Required unless domain_selection_type is all. When include, only these domains are targeted; when exclude, these domains are skipped.  (repeatable)
      --domain-selection-type string   Domain selection type (one of: all, include, exclude) (required)
      --filter-expr string             Wireshark-like filter expression (required)
      --is-enabled true|false          Enabled (one of: true, false)
      --name string                    Name (required)
      --note string                    Note
      --priority int                   Priority of the firewall rule
```

### vergecloud cdn account-firewall firewall-rules delete

Delete account-level firewall rule

```text
vergecloud cdn account-firewall firewall-rules delete <accountfirewallrule> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn account-firewall firewall-rules get

Get account-level firewall rule information

```text
vergecloud cdn account-firewall firewall-rules get <accountfirewallrule>
```

### vergecloud cdn account-firewall firewall-rules list

Get account-level firewall rules

```text
vergecloud cdn account-firewall firewall-rules list [flags]

      --order-by string     
      --order-type string   
      --page int            Set the desired page number
      --per-page int        Set how many items returned per page
      --search string       Search term
```

### vergecloud cdn account-firewall firewall-rules remove-domains

Detach domains from an account-level firewall rule

```text
vergecloud cdn account-firewall firewall-rules remove-domains <accountfirewallrule> [flags]

  -d, --data string              Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain-ids stringArray   List of domain IDs to attach to or detach from the account-level firewall rule. (required) (repeatable)
  -y, --yes[=true|false]         Do not ask for confirmation
```

### vergecloud cdn account-firewall firewall-rules reprioritize

Change priority of account-level firewall rules

```text
vergecloud cdn account-firewall firewall-rules reprioritize [flags]

      --after-rule-id string    ID of the rule you want to be prior to the selected rule
      --before-rule-id string   ID of the rule you want to follow the selected rule
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --rule-id string          ID of the rule you want to move (required)
```

### vergecloud cdn account-firewall firewall-rules update

Update the account-level firewall rule

```text
vergecloud cdn account-firewall firewall-rules update <accountfirewallrule> [flags]

      --action string           Action (one of: allow, deny, bypass, challenge)
      --action-details string   Action details (JSON)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --filter-expr string      Wireshark-like filter expression
      --is-enabled true|false   Enabled (one of: true, false)
      --name string             Name
      --note string             Note
      --priority int            Priority of the firewall rule
```

### vergecloud cdn account-firewall firewall-rules valid-domains

Get domains eligible for account-level firewall rules

```text
vergecloud cdn account-firewall firewall-rules valid-domains
```

## vergecloud cdn active-health-check

Manage active health check

### vergecloud cdn active-health-check create

Create a new health check

```text
vergecloud cdn active-health-check create <domain> [flags]

  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string      Description
      --interval int            In milliseconds (one of: 30000, 60000, 120000)
      --name string             Name
      --origin string           can be IP/Host when type is upstream, otherwise it must be a valid record ID
      --origin-type string      Origin type (one of: pool)
      --request-config string   Request config (JSON)
      --retries int             Number of immediate retries in case of a timeout
      --status true|false       The health-check is off or on (one of: true, false)
      --threshold int           Threshold
      --type string             Type (one of: TCP, HTTP, HTTPS)
      --upstreams stringArray   Upstreams (repeatable)
      --zones string            Zones (JSON)
```

### vergecloud cdn active-health-check delete

Delete a health check

```text
vergecloud cdn active-health-check delete <domain> <healthcheck> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn active-health-check get

Get a single health check

```text
vergecloud cdn active-health-check get <domain> <healthcheck>
```

### vergecloud cdn active-health-check list

Get the list of health checks

```text
vergecloud cdn active-health-check list <domain>
```

### vergecloud cdn active-health-check regions

Manage regions

### vergecloud cdn active-health-check regions list

Get the list of health check regions

```text
vergecloud cdn active-health-check regions list <domain>
```

### vergecloud cdn active-health-check reports

Manage reports

### vergecloud cdn active-health-check reports details

Get the detailed report of a health check

```text
vergecloud cdn active-health-check reports details <domain> [flags]

      --direction string   Set the direction of sorting
      --name string        Name of the health-check
      --page int           Set the desired page number
      --per-page int       Set how many items returned per page
      --period string      Select period -ending now- for report.
      --since string       
      --type string        Type of reports for the health check
      --until string       
      --upstream string    Upstream of the health-check monitoring
```

### vergecloud cdn active-health-check reports summary

Get the summary report of a health check

```text
vergecloud cdn active-health-check reports summary <domain> [flags]

      --direction string   Set the direction of sorting
      --name string        Name of the health-check
      --period string      Select period -ending now- for report.
      --since string       
      --until string       
      --upstream string    Upstream of the health-check monitoring
```

### vergecloud cdn active-health-check update

Update a health check

```text
vergecloud cdn active-health-check update <domain> <healthcheck> [flags]

  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string      Description
      --interval int            In milliseconds (one of: 30000, 60000, 120000)
      --name string             Name
      --origin string           can be IP/Host when type is upstream, otherwise it must be a valid record ID
      --origin-type string      Origin type (one of: pool)
      --request-config string   Request config (JSON)
      --retries int             Number of immediate retries in case of a timeout
      --status true|false       The health-check is off or on (one of: true, false)
      --threshold int           Threshold
      --type string             Type (one of: TCP, HTTP, HTTPS)
      --upstreams stringArray   Upstreams (repeatable)
      --zones string            Zones (JSON)
```

## vergecloud cdn advanced-load-balancing

Manage advanced load balancing

### vergecloud cdn advanced-load-balancing create

Create an Advanced Load Balancer

```text
vergecloud cdn advanced-load-balancing create <domain> [flags]

      --answer-mode string     Answer mode (one of: single, multi) (required)
  -d, --data string            Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string     Description
      --name string            Name (required)
      --pools string           Pools (JSON) (required)
      --record-type string     The single DNS family for every managed record and origin. (one of: a, aaaa) (required)
      --records string         Records (JSON) (required)
      --steering-mode string   Steering mode (one of: active-active, active-passive) (required)
```

### vergecloud cdn advanced-load-balancing delete

Delete an Advanced Load Balancer

```text
vergecloud cdn advanced-load-balancing delete <domain> <advancedloadbalancer> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn advanced-load-balancing get

Get an Advanced Load Balancer

```text
vergecloud cdn advanced-load-balancing get <domain> <advancedloadbalancer>
```

### vergecloud cdn advanced-load-balancing health-check

Manage health check

### vergecloud cdn advanced-load-balancing health-check create

Create a pool active health check

```text
vergecloud cdn advanced-load-balancing health-check create <domain> <advancedloadbalancer> <advancedloadbalancerpool> [flags]

      --agreement-rule string             How voting check-zone results become origin health. any: healthy if at least one voting zone passes. all: unhealthy if any voting zone fails. quorum: healthy or unhealthy only when a strict majority of pass/fail votes agree; otherwise no_data.  (one of: any, quorum, all) (required)
      --check-zones string                Check zones (JSON) (required)
  -d, --data string                       Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --interval-ms int                   Probe interval in milliseconds (30s, 60s, or 120s). (retry_count + 1) * timeout_ms must be strictly less than this value. (one of: 30000, 60000, 120000) (required)
      --notification-emails stringArray   Notification emails (repeatable)
      --notify true|false                 Notify (one of: true, false) (required)
      --probe string                      Probe (JSON) (required)
      --protocol string                   Protocol (one of: http, https, tcp) (required)
```

### vergecloud cdn advanced-load-balancing health-check delete

Remove a pool active health check

```text
vergecloud cdn advanced-load-balancing health-check delete <domain> <advancedloadbalancer> <advancedloadbalancerpool> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn advanced-load-balancing health-check get

Get a pool active health check

```text
vergecloud cdn advanced-load-balancing health-check get <domain> <advancedloadbalancer> <advancedloadbalancerpool>
```

### vergecloud cdn advanced-load-balancing health-check reports

Proxy current-key health-check reports

```text
vergecloud cdn advanced-load-balancing health-check reports <domain> <advancedloadbalancer> <advancedloadbalancerpool> [flags]

      --direction string   
      --origin-id string   
      --page int           Set the desired page number
      --per-page int       Set how many items returned per page
      --period int         
      --type string        
```

### vergecloud cdn advanced-load-balancing health-check update

Replace a pool active health check

```text
vergecloud cdn advanced-load-balancing health-check update <domain> <advancedloadbalancer> <advancedloadbalancerpool> [flags]

      --agreement-rule string             How voting check-zone results become origin health. any: healthy if at least one voting zone passes. all: unhealthy if any voting zone fails. quorum: healthy or unhealthy only when a strict majority of pass/fail votes agree; otherwise no_data.  (one of: any, quorum, all) (required)
      --check-zones string                Check zones (JSON) (required)
  -d, --data string                       Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --interval-ms int                   Probe interval in milliseconds (30s, 60s, or 120s). (retry_count + 1) * timeout_ms must be strictly less than this value. (one of: 30000, 60000, 120000) (required)
      --notification-emails stringArray   Notification emails (repeatable)
      --notify true|false                 Notify (one of: true, false) (required)
      --probe string                      Probe (JSON)
      --protocol string                   Protocol (one of: http, https, tcp) (required)
```

### vergecloud cdn advanced-load-balancing health-status-history

List Advanced Load Balancer health-status history

```text
vergecloud cdn advanced-load-balancing health-status-history <domain> <advancedloadbalancer> [flags]

      --cursor string         Opaque base64 cursor of occurred_at|id
      --from string           
      --origin-id string      
      --per-page int          Set how many items returned per page
      --pool-id string        
      --subject-type string   
      --to string             
```

### vergecloud cdn advanced-load-balancing list

List Advanced Load Balancers

```text
vergecloud cdn advanced-load-balancing list <domain> [flags]

      --page int       Set the desired page number
      --per-page int   Set how many items returned per page
```

### vergecloud cdn advanced-load-balancing update

Replace an Advanced Load Balancer

```text
vergecloud cdn advanced-load-balancing update <domain> <advancedloadbalancer> [flags]

      --answer-mode string     Answer mode (one of: single, multi) (required)
  -d, --data string            Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string     Description
      --name string            Name (required)
      --pools string           Pools (JSON) (required)
      --record-type string     The single DNS family for every managed record and origin. (one of: a, aaaa) (required)
      --records string         Records (JSON) (required)
      --steering-mode string   Steering mode (one of: active-active, active-passive) (required)
```

## vergecloud cdn aggregated-reports

Manage aggregated reports

### vergecloud cdn aggregated-reports charts

Charts of aggregated reports for domains

```text
vergecloud cdn aggregated-reports charts [flags]

      --asns string            Numbers of ASNs. To filter multiple ASNs, separate them using a comma
      --category-type string   Category of report
      --domains string         Name of domains. To filter multiple domains separate them using a comma
      --period string          Select period -ending now- for report.
      --pops string            Names of a pop sites. To filter multiple pops, separate them using a comma
      --report-type string     Type of report
```

### vergecloud cdn aggregated-reports details

List of aggregated reports for domains

```text
vergecloud cdn aggregated-reports details [flags]

      --asns string            Numbers of ASNs. To filter multiple ASNs, separate them using a comma
      --category-type string   Category of report
      --domains string         Name of domains. To filter multiple domains separate them using a comma
      --page int               Set the desired page number
      --per-page int           Set how many items returned per page
      --period string          Select period -ending now- for report.
      --pops string            Names of a pop sites. To filter multiple pops, separate them using a comma
```

### vergecloud cdn aggregated-reports filters

Combined filtering data for aggregated reports

```text
vergecloud cdn aggregated-reports filters [flags]

      --domains string   Name of domains. To filter multiple domains separate them using a comma
```

## vergecloud cdn caching

Manage caching

### vergecloud cdn caching get

Get caching settings

```text
vergecloud cdn caching get <domain>
```

### vergecloud cdn caching purge

Purge CDN Cache

```text
vergecloud cdn caching purge <domain> [flags]

  -d, --data string              Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --purge string             Purge (one of: all, individual) (required)
      --purge-urls stringArray   URLs to be purged from cache. Required if purge value is set to individual. (repeatable)
```

### vergecloud cdn caching update

Update caching settings

```text
vergecloud cdn caching update <domain> [flags]

      --cache-arg string                     Names of the query-string arguments to include in the cache key, separated by &. Used only when cache_args is false and cache_status is query_string; ignored otherwise. Requests that differ only in other arguments share a cache key only when cache_args is false and cache_arg is nonempty. 
      --cache-args true|false                Whether the whole query string is part of the cache key, or only the arguments listed in cache_arg. Applies only when cache_status is query_string. It has no effect when cache_status is off or uri.  | cache_args | cache_arg | Cache key uses | |---|---|---| | true | any value | the whole query string (cache_arg is kept but ignored) | | false | "" | the whole query string | | false | "filter&sort" | only the filter and sort arguments |  false does not remove the query string from the cache key. To ignore the query string, set cache_status to uri.  (one of: true, false)
      --cache-browser string                 Cache browser (one of: default, 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-bypass-on-cookie true|false    Ignore default behavior in caching set-cookie header (one of: true, false)
      --cache-consistent-uptime true|false   Cache consistent uptime (one of: true, false)
      --cache-cookie string                  Cookie variables to consider in cache (comma separated values)
      --cache-developer-mode true|false      Cache developer mode (one of: true, false)
      --cache-max-age string                 Cache max age (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-max-size int                   Maximum size of cacheable content in bytes
      --cache-page-any string                Cache page any (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-scheme true|false              To consider scheme (HTTP/HTTPs) in cache (one of: true, false)
      --cache-status string                  Cache status (one of: off, uri, query_string)
  -d, --data string                          Whole JSON request body, @file, or @- for stdin; other flags override its fields
```

## vergecloud cdn custom-pages

Manage custom pages

### vergecloud cdn custom-pages file

Manage file

### vergecloud cdn custom-pages file delete

Delete a custom page file

```text
vergecloud cdn custom-pages file delete <domain> <custompagefile> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn custom-pages file get

Get custom page file details

```text
vergecloud cdn custom-pages file get <domain> <custompagefile>
```

### vergecloud cdn custom-pages file update

Update a custom page file

```text
vergecloud cdn custom-pages file update <domain> <custompagefile> [flags]

      --active[=true|false]   
      --file string           HTML file to upload (required when type is file). Each upload creates a new file entry. (path to a file)
```

### vergecloud cdn custom-pages list

Get list of custom pages

```text
vergecloud cdn custom-pages list <domain>
```

### vergecloud cdn custom-pages update

Update custom page

```text
vergecloud cdn custom-pages update <domain> [flags]

      --file string   HTML file to upload (required when type is file). Each upload creates a new file entry. (path to a file)
      --page string   ddos_js and ddos_captcha can only be used with file type
      --type string   
      --url string    
```

## vergecloud cdn customer-domain

Manage customer domain

### vergecloud cdn customer-domain create

Create new customer domain

```text
vergecloud cdn customer-domain create <domain> [flags]

  -d, --data string       Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain string     Customer-owned domain name to register it should be a partial domain(e.g. app.tenant.example). (required)
      --protocol string   Optional edge-to-origin protocol. When omitted, inherits the provider domain's load balancing protocol.  (one of: auto, http, https)
      --ssl string        SSL (JSON)
      --upstream string   Optional upstream host the customer's CNAME will target. When omitted, defaults to the provider apex. When supplied, must be either the provider apex or <record>.<provider> where <record> is a cloud-compatible DNS record (A / AAAA / CNAME / ANAME) that already exists in the provider zone. 
```

### vergecloud cdn customer-domain delete

Delete customer domain

```text
vergecloud cdn customer-domain delete <domain> <customerdomain> [flags]

      --id string          Must equal the target customer domain id (same safety pattern as DELETE domain).
  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn customer-domain get

Get customer domain details

```text
vergecloud cdn customer-domain get <domain> <customerdomain>
```

### vergecloud cdn customer-domain list

List customer domains

```text
vergecloud cdn customer-domain list <domain> [flags]

      --order string     Order domains in ascending or descending order
      --page int         Set the desired page number
      --per-page int     Set how many items returned per page
      --search string    Search term
      --sort-by string   Sort domains by a specific field
```

### vergecloud cdn customer-domain update

Update customer domain

```text
vergecloud cdn customer-domain update <domain> <customerdomain> [flags]

  -d, --data string       Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --protocol string   New edge-to-origin protocol. Same validation as on create. Omitting the field leaves the current protocol unchanged.  (one of: auto, http, https)
      --ssl string        SSL (JSON)
      --upstream string   New upstream host. Same validation as on create. Omitting the field leaves the current upstream unchanged; sending null resets it to the provider apex. 
```

## vergecloud cdn ddos

Manage ddos

### vergecloud cdn ddos reprioritize

Change priority of DDoS rules

```text
vergecloud cdn ddos reprioritize <domain> [flags]

      --after-rule-id string    ID of the rule you want to be prior to the selected rule
      --before-rule-id string   ID of the rule you want to follow the selected rule
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --rule-id string          ID of the rule you want to move (required)
```

### vergecloud cdn ddos rules

Manage rules

### vergecloud cdn ddos rules create

Create new DDoS protection rule

```text
vergecloud cdn ddos rules create <domain> [flags]

      --action string           Action (one of: passthrough, protect)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string      Description
      --is-enabled true|false   Enabled (one of: true, false)
      --sources stringArray     Sources (repeatable)
      --url-pattern string      - ? matches any single character. - * matches any (possibly empty) sequence of characters. - ** matches the current directory and arbitrary subdirectories. This sequence must form a single path component, so both **a and b** are invalid and will result in an error. A sequence of more than two consecutive * characters is also invalid. - [...] matches any character inside the brackets. Character sequences can also specify ranges of characters, as ordered by Unicode, so e.g. [0-9] specifies any character between 0 and 9 inclusive. An unclosed bracket is invalid. - [!...] is the negation of [...], i.e. it matches any characters not in the brackets. - The metacharacters ?, *, [, ] can be matched by using brackets (e.g. [?]). When a ] occurs immediately following [ or [! then it is interpreted as being part of, rather then ending, the character set, so ] and NOT ] can be matched by []] and [!]] respectively. The - character can be specified inside a character sequence pattern by placing it at the start or the end, e.g. [abc-]. 
```

### vergecloud cdn ddos rules delete

Delete DDoS protection rule

```text
vergecloud cdn ddos rules delete <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn ddos rules get

Get DDoS protection's rule information

```text
vergecloud cdn ddos rules get <domain> <id>
```

### vergecloud cdn ddos rules list

Get DDoS Protection Rules

```text
vergecloud cdn ddos rules list <domain> [flags]

      --order-by string     
      --order-type string   
      --page int            Set the desired page number
      --per-page int        Set how many items returned per page
      --search string       Search term
```

### vergecloud cdn ddos rules update

Update the DDoS protection rule

```text
vergecloud cdn ddos rules update <domain> <id> [flags]

      --action string           Action (one of: passthrough, protect)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string      Description
      --is-enabled true|false   Enabled (one of: true, false)
      --sources stringArray     Sources (repeatable)
      --url-pattern string      - ? matches any single character. - * matches any (possibly empty) sequence of characters. - ** matches the current directory and arbitrary subdirectories. This sequence must form a single path component, so both **a and b** are invalid and will result in an error. A sequence of more than two consecutive * characters is also invalid. - [...] matches any character inside the brackets. Character sequences can also specify ranges of characters, as ordered by Unicode, so e.g. [0-9] specifies any character between 0 and 9 inclusive. An unclosed bracket is invalid. - [!...] is the negation of [...], i.e. it matches any characters not in the brackets. - The metacharacters ?, *, [, ] can be matched by using brackets (e.g. [?]). When a ] occurs immediately following [ or [! then it is interpreted as being part of, rather then ending, the character set, so ] and NOT ] can be matched by []] and [!]] respectively. The - character can be specified inside a character sequence pattern by placing it at the start or the end, e.g. [abc-]. 
```

### vergecloud cdn ddos settings

Manage settings

### vergecloud cdn ddos settings get

Get DDoS protection settings

```text
vergecloud cdn ddos settings get <domain>
```

### vergecloud cdn ddos settings update

Update domain's DDoS protection configuration

```text
vergecloud cdn ddos settings update <domain> [flags]

      --captcha-service string   Captcha service (one of: recaptcha, hcaptcha)
  -d, --data string              Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --https-only true|false    Adds "SameSite=None; Secure" to set-cookie header (one of: true, false)
      --preflight string         Preflight (JSON)
      --protection-mode string   Protection mode (one of: off, cookie, javascript, captcha)
      --ttl int                  Time in seconds for cookie max-age
```

## vergecloud cdn dns

Manage dns

### vergecloud cdn dns dns-records

Manage dns records

### vergecloud cdn dns dns-records cloud

Toggle the proxy (cloud) status of a DNS record

```text
vergecloud cdn dns dns-records cloud <domain> <id> [flags]

      --cloud true|false   Cloud (one of: true, false) (required)
  -d, --data string        Whole JSON request body, @file, or @- for stdin; other flags override its fields
```

### vergecloud cdn dns dns-records create

Create new DNS record

```text
vergecloud cdn dns dns-records create <domain> [flags]

      --cloud true|false        Cloud (one of: true, false)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --ip-filter-mode string   IP filter mode (JSON)
      --name string             Name
      --ttl int                 TTL (one of: 120, 180, 300, 600, 900, 1800, 3600, 7200, 18000, 43200, 86400, 172800, 432000)
      --type string             Type (one of: a, aaaa, ns, txt, cname, aname, mx, srv, spf, dkim, ptr, tlsa, caa)
      --upstream-https string   Upstream HTTPS (one of: default, auto, http, https)
      --value string            Value (JSON)
```

### vergecloud cdn dns dns-records delete

Remove a DNS record

```text
vergecloud cdn dns dns-records delete <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn dns dns-records dns-sec

Manage dns sec

### vergecloud cdn dns dns-records dns-sec get

Get status of DNSSEC

```text
vergecloud cdn dns dns-records dns-sec get <domain>
```

### vergecloud cdn dns dns-records dns-sec update

Update DNSSEC status

```text
vergecloud cdn dns dns-records dns-sec update <domain> [flags]

  -d, --data string         Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --enable true|false   Whether DNSSEC should be enabled (true) or disabled (false). (one of: true, false) (required)
      --rotate true|false   When enable is true, regenerate both ZSK and KSK signing keys and compute a new DS record. Ignored when enable is false. When false, existing keys are reused if already present. (one of: true, false)
```

### vergecloud cdn dns dns-records export

Export DNS records using BIND file

```text
vergecloud cdn dns dns-records export <domain>
```

### vergecloud cdn dns dns-records get

Get information of a record

```text
vergecloud cdn dns dns-records get <domain> <id>
```

### vergecloud cdn dns dns-records import

Import DNS records using BIND file

```text
vergecloud cdn dns dns-records import <domain> [flags]

      --f-zone-file string    (path to a file)
```

### vergecloud cdn dns dns-records list

Get list of DNS records

```text
vergecloud cdn dns dns-records list <domain> [flags]

      --page int        Set the desired page number
      --per-page int    Set how many items returned per page
      --search string   Search term
      --type string     Type of a dns record. To filter multiple types separate them using a comma
```

### vergecloud cdn dns dns-records update

Update a DNS record

```text
vergecloud cdn dns dns-records update <domain> <id> [flags]

      --cloud true|false        Cloud (one of: true, false)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --ip-filter-mode string   IP filter mode (JSON)
      --name string             Name
      --ttl int                 TTL (one of: 120, 180, 300, 600, 900, 1800, 3600, 7200, 18000, 43200, 86400, 172800, 432000)
      --type string             Type (one of: a, aaaa, ns, txt, cname, aname, mx, srv, spf, dkim, ptr, tlsa, caa)
      --upstream-https string   Upstream HTTPS (one of: default, auto, http, https)
      --value string            Value (JSON)
```

## vergecloud cdn domains

Manage domains

### vergecloud cdn domains clone

Clone a domain config from another one

```text
vergecloud cdn domains clone <domain> [flags]

  -d, --data string            Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --from string            The domain to copy the configuration from. (required)
      --sections stringArray   The sections to clone. Omit it to clone every section.  - dns_records: DNS records, except the ones the platform manages. The nameservers   and the CNAME-setup target are never cloned. - general: general settings - caching: caching settings - acceleration: acceleration and image resize settings - ssl: SSL/TLS settings. The target keeps its certificates and certificate mode,   and a clone never turns HTTPS off. - page_rules: page rules - custom_pages: custom pages, except whether the domain is under construction - firewall: firewall settings and rules - ddos: DDoS settings and rules - rate_limit: rate-limit settings and rules - waf: WAF settings, rules and packages - load_balancers: load-balancing settings, and load balancers with their pools,   origins and health checks - response_transforms: response transforms  (one of: dns_records, general, caching, acceleration, ssl, page_rules, custom_pages, firewall, ddos, rate_limit, waf, load_balancers, response_transforms) (repeatable)
```

### vergecloud cdn domains cname-setup

Manage cname setup

### vergecloud cdn domains cname-setup check

Check Cname Setup to find whether domain is activated

```text
vergecloud cdn domains cname-setup check <domain>
```

### vergecloud cdn domains cname-setup default

Get the domain organization default custom CNAME

```text
vergecloud cdn domains cname-setup default <domain>
```

### vergecloud cdn domains cname-setup reset

Reset the custom record of CNAME Setup to the default value

```text
vergecloud cdn domains cname-setup reset <domain> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn domains cname-setup set

Set a custom record for using CNAME Setup

```text
vergecloud cdn domains cname-setup set <domain> [flags]

      --address string   Address (required)
  -d, --data string      Whole JSON request body, @file, or @- for stdin; other flags override its fields
```

### vergecloud cdn domains create

Create new domain

```text
vergecloud cdn domains create [flags]

  -d, --data string                     Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain string                   Name of the domain (required)
      --domain-type string              If you want to register a subdomain, you can use cname setup by sending partial type (one of: full, partial)
      --import-dns-records true|false   If set to true, Automatically creates A records for the root (@) and www, and attempts to detect and add a wildcard (*) record based on DNS resolution. (one of: true, false)
```

### vergecloud cdn domains delete

Remove the domain

```text
vergecloud cdn domains delete <domain> [flags]

      --id string          
  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn domains get

Get information of the domain

```text
vergecloud cdn domains get <domain>
```

### vergecloud cdn domains glue-ips

Manage glue ips

### vergecloud cdn domains glue-ips get

Read the effective nameserver glue IPs for the domain

```text
vergecloud cdn domains glue-ips get <domain>
```

### vergecloud cdn domains list

Get the list of domains

```text
vergecloud cdn domains list [flags]

      --aggr-report[=true|false]   Fetch only domains which have aggregated reports enabled
      --order string               Order domains in ascending or descending order
      --page int                   Set the desired page number
      --per-page int               Set how many items returned per page
      --search string              Search term
      --sort-by string             Sort domains by a specific field
      --statuses stringArray       Filter domains by statuses. Accepts a single value, comma-separated values, or repeated parameters (e.g. statuses=active&statuses=inactive). (repeatable)
```

### vergecloud cdn domains nameservers

Manage nameservers

### vergecloud cdn domains nameservers check

Check NS to find whether domain is activated

```text
vergecloud cdn domains nameservers check <domain>
```

### vergecloud cdn domains nameservers default

Get the domain organization default NS keys

```text
vergecloud cdn domains nameservers default <domain>
```

### vergecloud cdn domains nameservers optional

Use optional NS keys

```text
vergecloud cdn domains nameservers optional <domain>
```

### vergecloud cdn domains nameservers reset

Reset custom Nameserver keys to the default values for the domain

```text
vergecloud cdn domains nameservers reset <domain> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn domains nameservers set

Set custom NS records for the domain

```text
vergecloud cdn domains nameservers set <domain> [flags]

  -d, --data string           Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --ns-keys stringArray   Desired NS hostnames for the domain, in slot order. Values are normalized before validation: surrounding whitespace is trimmed, a trailing dot is removed, and the hostname is lowercased. Duplicates after normalization are rejected.  The list must hold at least 2 entries and at most the domain's custom_ns_limit (default 2, raised to 3 only by an administrator). While the domain has dedicated glue pairs assigned, the number of entries must stay exactly the same - hostnames may be renamed, but a slot cannot be added or removed until an administrator releases or replaces the dedicated assignment.  (repeatable)
```

### vergecloud cdn domains redirect

Manage redirect

### vergecloud cdn domains redirect get

Get redirect settings

```text
vergecloud cdn domains redirect get <domain>
```

### vergecloud cdn domains redirect update

Update redirect settings

```text
vergecloud cdn domains redirect update <domain> [flags]

  -d, --data string                Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --f-redirect-to-www string   F redirect to www (one of: off, www, root)
```

## vergecloud cdn firewall

Manage firewall

### vergecloud cdn firewall firewall-templates

Manage firewall templates

### vergecloud cdn firewall firewall-templates get

Get an active firewall template by ID

```text
vergecloud cdn firewall firewall-templates get <firewalltemplate>
```

### vergecloud cdn firewall firewall-templates list

List firewall filter templates

```text
vergecloud cdn firewall firewall-templates list [flags]

      --page int       Set the desired page number
      --per-page int   Set how many items returned per page
```

### vergecloud cdn firewall reprioritize

Change priority of firewall rules

```text
vergecloud cdn firewall reprioritize <domain> [flags]

      --after-rule-id string    ID of the rule you want to be prior to the selected rule
      --before-rule-id string   ID of the rule you want to follow the selected rule
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --rule-id string          ID of the rule you want to move (required)
```

### vergecloud cdn firewall rules

Manage rules

### vergecloud cdn firewall rules create

Create new firewall rule

```text
vergecloud cdn firewall rules create <domain> [flags]

      --action string           Action (one of: allow, deny, bypass, challenge) (required)
      --action-details string   Action details (JSON)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --filter-expr string      Wireshark-like filter expression (required)
      --is-enabled true|false   Enabled (one of: true, false)
      --name string             Name (required)
      --note string             Note
      --priority int            Priority of the firewall rule
```

### vergecloud cdn firewall rules delete

Delete firewall rule

```text
vergecloud cdn firewall rules delete <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn firewall rules get

Get firewall rule information

```text
vergecloud cdn firewall rules get <domain> <id>
```

### vergecloud cdn firewall rules list

Get domain's firewall rules

```text
vergecloud cdn firewall rules list <domain> [flags]

      --order-by string     
      --order-type string   
      --page int            Set the desired page number
      --per-page int        Set how many items returned per page
      --search string       Search term
```

### vergecloud cdn firewall rules update

Update the firewall rule

```text
vergecloud cdn firewall rules update <domain> <id> [flags]

      --action string           Action (one of: allow, deny, bypass, challenge)
      --action-details string   Action details (JSON)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --filter-expr string      Wireshark-like filter expression
      --is-enabled true|false   Enabled (one of: true, false)
      --name string             Name
      --note string             Note
      --priority int            Priority of the firewall rule
```

### vergecloud cdn firewall settings

Manage settings

### vergecloud cdn firewall settings get

Get domain's firewall configuration

```text
vergecloud cdn firewall settings get <domain>
```

### vergecloud cdn firewall settings update

Update domain's firewall configuration

```text
vergecloud cdn firewall settings update <domain> [flags]

  -d, --data string                        Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --default-action string              Default action (one of: allow, deny, drop, bypass, challenge)
      --default-action-details string      Default action details (JSON)
      --skip-global-firewall true|false    Shows whether global firewall should be skipped for the domain or not (one of: true, false)
      --skip-global-whitelist true|false   Shows whether global whitelist should be skipped for the domain or not (one of: true, false)
      --verify-sni true|false              True to verify that SNI and hostname are equal (one of: true, false)
```

## vergecloud cdn host-header-whitelist

Manage host header whitelist

### vergecloud cdn host-header-whitelist domains

Manage domains

### vergecloud cdn host-header-whitelist domains create

Add per-organization Host header whitelist entry

```text
vergecloud cdn host-header-whitelist domains create <domain> [flags]

  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --target-account string   Target CDN organization to allow using this domain as Host. Must differ from this domain's owner organization and must be a valid organization identifier. Ignored (with 422 on domain) if the domain is globally whitelisted. (required)
```

### vergecloud cdn host-header-whitelist domains delete

Remove per-organization Host header whitelist entry

```text
vergecloud cdn host-header-whitelist domains delete <domain> <target-account> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn host-header-whitelist domains list

Get Host header whitelist state

```text
vergecloud cdn host-header-whitelist domains list <domain>
```

### vergecloud cdn host-header-whitelist domains settings

Set global Host header allowlist for this domain

```text
vergecloud cdn host-header-whitelist domains settings <domain> [flags]

  -d, --data string         Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --global true|false   If true, this domain is added to the global Host allowlist. If false, the global entry is removed. (one of: true, false) (required)
```

## vergecloud cdn lists

Manage lists

### vergecloud cdn lists create

Store new List

```text
vergecloud cdn lists create [flags]

  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string   Description
      --name string          Name (required)
      --type string          Type (one of: ip, number, bytes) (required)
      --values string        Values (JSON) (required)
```

### vergecloud cdn lists delete

Delete List

```text
vergecloud cdn lists delete <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn lists get

Get an existing List

```text
vergecloud cdn lists get <id>
```

### vergecloud cdn lists items

Manage items

### vergecloud cdn lists items create

Add new items to the list

```text
vergecloud cdn lists items create <id> [flags]

  -d, --data string     Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --values string   Values (JSON)
```

### vergecloud cdn lists items delete

Delete an item from the list

```text
vergecloud cdn lists items delete <id> <item-id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn lists list

Get the list of Lists

```text
vergecloud cdn lists list [flags]

      --name string    
      --page int       Set the desired page number
      --per-page int   Set how many items returned per page
      --scope string   
      --type string    
```

### vergecloud cdn lists update

Update an existing List

```text
vergecloud cdn lists update <id> [flags]

  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string   Description
      --type string          Cannot be changed. When sent, it must equal the current type of the list. (one of: ip, number, bytes)
```

## vergecloud cdn load-balancing

Manage load balancing

### vergecloud cdn load-balancing create

Create a new load balancer

```text
vergecloud cdn load-balancing create <domain> [flags]

  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string   Description
      --method string        Method (one of: failover, cluster_rr, cluster_chash) (required)
      --name string          Name (required)
      --status true|false    Status (one of: true, false) (required)
      --time-slice string    Human friendly time duration for which a pool will uninterruptedly be selected in cluster_rr strategy, i.e. pools will switch once every time slice.
```

### vergecloud cdn load-balancing delete

Remove a load balancer

```text
vergecloud cdn load-balancing delete <domain> <loadbalancerid> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn load-balancing get

Get load balancer information

```text
vergecloud cdn load-balancing get <domain> <loadbalancerid>
```

### vergecloud cdn load-balancing list

Get list of load balancers

```text
vergecloud cdn load-balancing list <domain>
```

### vergecloud cdn load-balancing pools

Manage pools

### vergecloud cdn load-balancing pools create

Create a new pool for the load balancer

```text
vergecloud cdn load-balancing pools create <domain> <loadbalancerid> [flags]

  -d, --data string                      Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string               Description
      --grpc-status true|false           When set to true, incoming gRPC requests are forwarded using the gRPC protocol. (one of: true, false)
      --id string                        ID
      --keepalive string                 Keepalive (one of: on, off) (required)
      --method string                    Method (one of: cluster_rr, cluster_chash) (required)
      --name string                      Name (required)
      --next-upstream-tcp string         Try another server when the first one failed if on (one of: on, off) (required)
      --next-upstream-tcp-codes string   Next upstream tcp codes (JSON)
      --origins string                   Origins (JSON)
      --priority int                     Zero means the default pool
      --regions stringArray              Regions (repeatable)
      --status true|false                Status (one of: true, false) (required)
```

### vergecloud cdn load-balancing pools delete

Remove a load balancer pool

```text
vergecloud cdn load-balancing pools delete <domain> <loadbalancerid> <loadbalancerpoolid> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn load-balancing pools get

Get load balancer pool information

```text
vergecloud cdn load-balancing pools get <domain> <loadbalancerid> <loadbalancerpoolid>
```

### vergecloud cdn load-balancing pools list

Get the list of pools of a load balancer

```text
vergecloud cdn load-balancing pools list <domain> <loadbalancerid>
```

### vergecloud cdn load-balancing pools origins

Manage origins

### vergecloud cdn load-balancing pools origins create

Create a new origin in the pool of the load balancer

```text
vergecloud cdn load-balancing pools origins create <domain> <loadbalancerid> <loadbalancerpoolid> [flags]

      --address string       Address (required)
  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --host-header string   Host header
      --id string            ID
      --name string          Name
      --port int             Port (required)
      --protocol string      Protocol (one of: auto, http, https) (required)
      --status true|false    Status (one of: true, false) (required)
      --weight int           Weight (required)
```

### vergecloud cdn load-balancing pools origins delete

Remove an origin from the pool of the load balancer

```text
vergecloud cdn load-balancing pools origins delete <domain> <loadbalancerid> <loadbalancerpoolid> <loadbalancerpooloriginid> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn load-balancing pools origins get

Get load balancer origin information

```text
vergecloud cdn load-balancing pools origins get <domain> <loadbalancerid> <loadbalancerpoolid> <loadbalancerpooloriginid>
```

### vergecloud cdn load-balancing pools origins list

Get list of origins of a pool

```text
vergecloud cdn load-balancing pools origins list <domain> <loadbalancerid> <loadbalancerpoolid>
```

### vergecloud cdn load-balancing pools origins update

Update an existing origin of the pool

```text
vergecloud cdn load-balancing pools origins update <domain> <loadbalancerid> <loadbalancerpoolid> <loadbalancerpooloriginid> [flags]

      --address string       Address (required)
  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --host-header string   Host header
      --id string            ID
      --name string          Name
      --port int             Port (required)
      --protocol string      Protocol (one of: auto, http, https) (required)
      --status true|false    Status (one of: true, false) (required)
      --weight int           Weight (required)
```

### vergecloud cdn load-balancing pools patch

Update an existing load balancer pool without origins

```text
vergecloud cdn load-balancing pools patch <domain> <loadbalancerid> <loadbalancerpoolid> [flags]

  -d, --data string                      Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string               Description
      --grpc-status true|false           When set to true, incoming gRPC requests are forwarded using the gRPC protocol. (one of: true, false)
      --id string                        ID
      --keepalive string                 Keepalive (one of: on, off)
      --method string                    Method (one of: cluster_rr, cluster_chash)
      --name string                      Name
      --next-upstream-tcp string         Try another server when the first one failed if on (one of: on, off)
      --next-upstream-tcp-codes string   Next upstream tcp codes (JSON)
      --priority int                     Zero means the default pool
      --regions stringArray              Regions (repeatable)
      --status true|false                Status (one of: true, false)
```

### vergecloud cdn load-balancing pools reprioritize

Reorder the priority of load balancer pools

```text
vergecloud cdn load-balancing pools reprioritize <domain> <loadbalancerid> [flags]

      --after-pool-id string    ID of the pool you want to be prior to the selected pool
      --before-pool-id string   ID of the pool you want to follow the selected pool
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --pool-id string          ID of the pool you want to move
```

### vergecloud cdn load-balancing pools update

Update an existing load balancer pool with origins

```text
vergecloud cdn load-balancing pools update <domain> <loadbalancerid> <loadbalancerpoolid> [flags]

  -d, --data string                      Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string               Description
      --grpc-status true|false           When set to true, incoming gRPC requests are forwarded using the gRPC protocol. (one of: true, false)
      --id string                        ID
      --keepalive string                 Keepalive (one of: on, off) (required)
      --method string                    Method (one of: cluster_rr, cluster_chash) (required)
      --name string                      Name (required)
      --next-upstream-tcp string         Try another server when the first one failed if on (one of: on, off) (required)
      --next-upstream-tcp-codes string   Next upstream tcp codes (JSON)
      --origins string                   Origins (JSON)
      --priority int                     Zero means the default pool
      --regions stringArray              Regions (repeatable)
      --status true|false                Status (one of: true, false) (required)
```

### vergecloud cdn load-balancing regions

Get list of regions for load balancers

```text
vergecloud cdn load-balancing regions <domain>
```

### vergecloud cdn load-balancing settings

Manage settings

### vergecloud cdn load-balancing settings get

Get list of domain load balancer global settings

```text
vergecloud cdn load-balancing settings get <domain>
```

### vergecloud cdn load-balancing settings update

Update domain's global load balancer settings

```text
vergecloud cdn load-balancing settings update <domain> [flags]

  -d, --data string                      Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --fail-timeout string              Human friendly time duration.
      --grpc-status true|false           Enables gRPC proxying for this domain. When set to true, incoming gRPC requests are forwarded using the gRPC protocol. This requires upstream services to support gRPC. If disabled or unset, standard HTTP proxying is used instead. (one of: true, false)
      --keepalive string                 Keepalive (one of: on, off)
      --max-fails float                  Zero will disable failing strategy.
      --method string                    Method (one of: cluster_rr, cluster_chash)
      --next-upstream-tcp string         Try another server when the first one failed if on (one of: on, off)
      --next-upstream-tcp-codes string   Next upstream tcp codes (JSON)
      --protocol string                  Protocol (one of: auto, http, https)
```

### vergecloud cdn load-balancing update

Update a load balancer

```text
vergecloud cdn load-balancing update <domain> <loadbalancerid> [flags]

  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string   Description
      --method string        Method (one of: failover, cluster_rr, cluster_chash)
      --name string          Name
      --status true|false    Status (one of: true, false)
      --time-slice string    Human friendly time duration for which a pool will uninterruptedly be selected in cluster_rr strategy, i.e. pools will switch once every time slice.
```

## vergecloud cdn log-forwarders

Manage log forwarders

### vergecloud cdn log-forwarders create

Create new log forwarder

```text
vergecloud cdn log-forwarders create <domain> [flags]

      --connection-type string    Connection type (one of: alibaba_s3, amazon_s3, custom_s3, loggly, datadog, syslog, kafka) (required)
  -d, --data string               Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --data-fields string        Selected log fields to include in the forwarded logs (JSON)
      --data-format-expr string   Expression that filters which log events are forwarded
      --description string        Description
      --mask-rules string         Rules for masking sensitive data in forwarded logs (JSON)
      --name string               Name (required)
      --settings string           Settings (JSON) (required)
      --status true|false         Status (one of: true, false) (required)
      --type string               Type (one of: access, waf, dns, error, event) (required)
```

### vergecloud cdn log-forwarders delete

Delete a log forwarder

```text
vergecloud cdn log-forwarders delete <domain> <logforwarderid> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn log-forwarders get

Show a log forwarder's details based on given id

```text
vergecloud cdn log-forwarders get <domain> <logforwarderid>
```

### vergecloud cdn log-forwarders list

Show list of log forwarders for given domain

```text
vergecloud cdn log-forwarders list <domain> [flags]

      --name string         Filter log forwarders by name
      --page int            Set the desired page number
      --per-page int        Set how many items returned per page
      --types stringArray   Filter log forwarders by type (repeatable)
```

### vergecloud cdn log-forwarders update

Update a log forwarder

```text
vergecloud cdn log-forwarders update <domain> <logforwarderid> [flags]

      --connection-type string    Connection type (one of: alibaba_s3, amazon_s3, custom_s3, loggly, datadog, syslog, kafka) (required)
  -d, --data string               Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --data-fields string        Selected log fields to include in the forwarded logs (JSON)
      --data-format-expr string   Expression that filters which log events are forwarded
      --description string        Description
      --mask-rules string         Rules for masking sensitive data in forwarded logs (JSON)
      --name string               Name (required)
      --settings string           Settings (JSON) (required)
      --status true|false         Status (one of: true, false) (required)
      --type string               Type (one of: access, waf, dns, error, event) (required)
```

### vergecloud cdn log-forwarders update status

Update a log forwarder's status

```text
vergecloud cdn log-forwarders update status <domain> <logforwarderid> [flags]

  -d, --data string         Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --status true|false   Status (one of: true, false)
```

## vergecloud cdn page-rules

Manage page rules

### vergecloud cdn page-rules create

Create new page-rule

```text
vergecloud cdn page-rules create <domain> [flags]

      --acceleration string                           Acceleration (JSON)
      --cache-any string                              Cache any (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-arg string                              Names of the query-string arguments to include in the cache key, separated by &. Used only when cache_args is false and cache_level is query_string; ignored otherwise. Requests that differ only in other arguments share a cache key only when cache_args is false and cache_arg is nonempty. 
      --cache-args true|false                         Whether the whole query string is part of the cache key, or only the arguments listed in cache_arg. Applies only when cache_level is query_string. It has no effect when cache_level is off or uri.  | cache_args | cache_arg | Cache key uses | |---|---|---| | true | any value | the whole query string (cache_arg is kept but ignored) | | false | "" | the whole query string | | false | "filter&sort" | only the filter and sort arguments |  false does not remove the query string from the cache key. To ignore the query string, set cache_level to uri.  (one of: true, false)
      --cache-browser string                          Cache browser (one of: default, 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-by-device-type true|false               Cache by device type (one of: true, false)
      --cache-bypass-on-cookie true|false             Ignore default behavior in caching set-cookie header (one of: true, false)
      --cache-cookie string                           Cookie variables to consider in cache (comma separated values)
      --cache-ignore-vary true|false                  Ignore default behavior in caching vary header (one of: true, false)
      --cache-level string                            Cache level (one of: off, uri, query_string)
      --cache-max-age string                          Cache max age (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-scheme true|false                       Cache scheme (one of: true, false)
      --change-host-header-for-cname-records string   Change host header for CNAME records
      --cluster-id string                             Cluster ID
      --cluster-status true|false                     Cluster status (one of: true, false)
      --cors-header string                            Cors header
  -d, --data string                                   Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain-id string                              Domain ID
      --edge-compute-id string                        UUID of an edge compute. Send null to clear it, or omit the field to keep the current value. This field is in alpha version.
      --fw-status true|false                          Shows whether firewall is enabled or not (one of: true, false)
      --image-resize string                           Image resize (JSON)
      --load-balancer string                          Name or ID of the load balancer
      --origin-cache-control true|false               Origin cache control (one of: true, false)
      --redirect string                               Redirect (JSON)
      --req-custom-headers string                     Req custom headers (JSON)
      --req-hide-headers stringArray                  Req hide headers (repeatable)
      --res-custom-headers string                     Res custom headers (JSON)
      --res-hide-headers stringArray                  Res hide headers (repeatable)
      --rewrite-url string                            You cannot combine rewrite with redirect and secure link
      --seq int                                       Order of the page-rule
      --set-upstream-timeout string                   Set upstream timeout (JSON)
      --slink-md5 stringArray                         Slink md5 (one of: remote_addr, file, expires, url, uri) (repeatable)
      --slink-secret string                           Slink secret
      --slink-status true|false                       Secure link is enabled or not (one of: true, false)
      --status true|false                             Is the page-rule enabled? (one of: true, false)
      --url string                                    URL pattern of target pages
      --url-type string                               This flag is deprecated in favor of is_protected flag (one of: default, index, directory, extension, page, regex)
      --waf-status true|false                         WAF status (one of: true, false)
```

### vergecloud cdn page-rules delete

Delete the page-rule

```text
vergecloud cdn page-rules delete <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn page-rules diff

Manage diff

### vergecloud cdn page-rules diff get

Get the page-rule's exceptions

```text
vergecloud cdn page-rules diff get <domain> <id>
```

### vergecloud cdn page-rules diff update

Update the page-rule's exceptions

```text
vergecloud cdn page-rules diff update <domain> <id> [flags]

      --acceleration string                           Acceleration (JSON)
      --cache-any string                              Cache any (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-arg string                              Names of the query-string arguments to include in the cache key, separated by &. Used only when cache_args is false and cache_level is query_string; ignored otherwise. Requests that differ only in other arguments share a cache key only when cache_args is false and cache_arg is nonempty. 
      --cache-args true|false                         Whether the whole query string is part of the cache key, or only the arguments listed in cache_arg. Applies only when cache_level is query_string. It has no effect when cache_level is off or uri.  | cache_args | cache_arg | Cache key uses | |---|---|---| | true | any value | the whole query string (cache_arg is kept but ignored) | | false | "" | the whole query string | | false | "filter&sort" | only the filter and sort arguments |  false does not remove the query string from the cache key. To ignore the query string, set cache_level to uri.  (one of: true, false)
      --cache-browser string                          Cache browser (one of: default, 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-by-device-type true|false               Cache by device type (one of: true, false)
      --cache-bypass-on-cookie true|false             Ignore default behavior in caching set-cookie header (one of: true, false)
      --cache-cookie string                           Cookie variables to consider in cache (comma separated values)
      --cache-ignore-vary true|false                  Ignore default behavior in caching vary header (one of: true, false)
      --cache-level string                            Cache level (one of: off, uri, query_string)
      --cache-max-age string                          Cache max age (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-scheme true|false                       Cache scheme (one of: true, false)
      --change-host-header-for-cname-records string   Change host header for CNAME records
      --cluster-id string                             Cluster ID
      --cluster-status true|false                     Cluster status (one of: true, false)
      --cors-header string                            Cors header
  -d, --data string                                   Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain-id string                              Domain ID
      --edge-compute-id string                        UUID of an edge compute. Send null to clear it, or omit the field to keep the current value. This field is in alpha version.
      --fw-status true|false                          Shows whether firewall is enabled or not (one of: true, false)
      --image-resize string                           Image resize (JSON)
      --load-balancer string                          Name or ID of the load balancer
      --origin-cache-control true|false               Origin cache control (one of: true, false)
      --redirect string                               Redirect (JSON)
      --req-custom-headers string                     Req custom headers (JSON)
      --req-hide-headers stringArray                  Req hide headers (repeatable)
      --res-custom-headers string                     Res custom headers (JSON)
      --res-hide-headers stringArray                  Res hide headers (repeatable)
      --rewrite-url string                            You cannot combine rewrite with redirect and secure link
      --seq int                                       Order of the page-rule
      --set-upstream-timeout string                   Set upstream timeout (JSON)
      --slink-md5 stringArray                         Slink md5 (one of: remote_addr, file, expires, url, uri) (repeatable)
      --slink-secret string                           Slink secret
      --slink-status true|false                       Secure link is enabled or not (one of: true, false)
      --status true|false                             Is the page-rule enabled? (one of: true, false)
      --url string                                    URL pattern of target pages
      --url-type string                               This flag is deprecated in favor of is_protected flag (one of: default, index, directory, extension, page, regex)
      --waf-status true|false                         WAF status (one of: true, false)
```

### vergecloud cdn page-rules get

Get the page-rule's information

```text
vergecloud cdn page-rules get <domain> <id>
```

### vergecloud cdn page-rules list

Get list of page-rules

```text
vergecloud cdn page-rules list <domain> [flags]

      --order string    Sort page rules in ascending or descending order base on seq
      --page int        Set the desired page number
      --per-page int    Set how many items returned per page
      --search string   Search term
```

### vergecloud cdn page-rules purge

Purge the page-rule

```text
vergecloud cdn page-rules purge <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn page-rules status

Manage status

### vergecloud cdn page-rules status update

Toggle status of the page-rule

```text
vergecloud cdn page-rules status update <domain> <id> [flags]

  -d, --data string         Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --status true|false   Status (one of: true, false)
```

### vergecloud cdn page-rules update

Update the page-rule

```text
vergecloud cdn page-rules update <domain> <id> [flags]

      --acceleration string                           Acceleration (JSON)
      --cache-any string                              Cache any (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-arg string                              Names of the query-string arguments to include in the cache key, separated by &. Used only when cache_args is false and cache_level is query_string; ignored otherwise. Requests that differ only in other arguments share a cache key only when cache_args is false and cache_arg is nonempty. 
      --cache-args true|false                         Whether the whole query string is part of the cache key, or only the arguments listed in cache_arg. Applies only when cache_level is query_string. It has no effect when cache_level is off or uri.  | cache_args | cache_arg | Cache key uses | |---|---|---| | true | any value | the whole query string (cache_arg is kept but ignored) | | false | "" | the whole query string | | false | "filter&sort" | only the filter and sort arguments |  false does not remove the query string from the cache key. To ignore the query string, set cache_level to uri.  (one of: true, false)
      --cache-browser string                          Cache browser (one of: default, 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-by-device-type true|false               Cache by device type (one of: true, false)
      --cache-bypass-on-cookie true|false             Ignore default behavior in caching set-cookie header (one of: true, false)
      --cache-cookie string                           Cookie variables to consider in cache (comma separated values)
      --cache-ignore-vary true|false                  Ignore default behavior in caching vary header (one of: true, false)
      --cache-level string                            Cache level (one of: off, uri, query_string)
      --cache-max-age string                          Cache max age (one of: 0s, 1s, 2s, 3s, 4s, 5s, 6s, 7s, 8s, 9s, 10s, 30s, 1m, 3m, 5m, 10m, 30m, 45m, 1h, 3h, 5h, 10h, 12h, 24h, 3d, 7d, 10d, 15d, 30d)
      --cache-scheme true|false                       Cache scheme (one of: true, false)
      --change-host-header-for-cname-records string   Change host header for CNAME records
      --cluster-id string                             Cluster ID
      --cluster-status true|false                     Cluster status (one of: true, false)
      --cors-header string                            Cors header
  -d, --data string                                   Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --domain-id string                              Domain ID
      --edge-compute-id string                        UUID of an edge compute. Send null to clear it, or omit the field to keep the current value. This field is in alpha version.
      --fw-status true|false                          Shows whether firewall is enabled or not (one of: true, false)
      --image-resize string                           Image resize (JSON)
      --load-balancer string                          Name or ID of the load balancer
      --origin-cache-control true|false               Origin cache control (one of: true, false)
      --redirect string                               Redirect (JSON)
      --req-custom-headers string                     Req custom headers (JSON)
      --req-hide-headers stringArray                  Req hide headers (repeatable)
      --res-custom-headers string                     Res custom headers (JSON)
      --res-hide-headers stringArray                  Res hide headers (repeatable)
      --rewrite-url string                            You cannot combine rewrite with redirect and secure link
      --seq int                                       Order of the page-rule
      --set-upstream-timeout string                   Set upstream timeout (JSON)
      --slink-md5 stringArray                         Slink md5 (one of: remote_addr, file, expires, url, uri) (repeatable)
      --slink-secret string                           Slink secret
      --slink-status true|false                       Secure link is enabled or not (one of: true, false)
      --status true|false                             Is the page-rule enabled? (one of: true, false)
      --url string                                    URL pattern of target pages
      --url-type string                               This flag is deprecated in favor of is_protected flag (one of: default, index, directory, extension, page, regex)
      --waf-status true|false                         WAF status (one of: true, false)
```

## vergecloud cdn rate-limiting

Manage rate limiting

### vergecloud cdn rate-limiting actions

Manage actions

### vergecloud cdn rate-limiting actions reprioritize

Change priority of Rate limiting's rules

```text
vergecloud cdn rate-limiting actions reprioritize <domain> [flags]

      --after-rule-id string    ID of the rule you want to be prior to the selected rule
      --before-rule-id string   ID of the rule you want to follow the selected rule
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --rule-id string          ID of the rule you want to move (required)
```

### vergecloud cdn rate-limiting rules

Manage rules

### vergecloud cdn rate-limiting rules create

Store new Rate limiting rule

```text
vergecloud cdn rate-limiting rules create <domain> [flags]

      --action string                 Action (one of: challenge, block)
      --action-details string         Action details (JSON)
      --allowed-methods stringArray   Allowed methods (one of: POST, GET, PUT, HEAD, DELETE, OPTIONS) (repeatable)
      --block-duration int            Block duration
      --burst int                     Burst
  -d, --data string                   Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string            Description
      --exclude-sources stringArray   Exclude sources (repeatable)
      --is-enabled true|false         Enabled (one of: true, false)
      --rate int                      Rate (required)
      --time-duration int             Time duration (required)
      --url-pattern string            - ? matches any single character. - * matches any (possibly empty) sequence of characters. - ** matches the current directory and arbitrary subdirectories. This sequence must form a single path component, so both **a and b** are invalid and will result in an error. A sequence of more than two consecutive * characters is also invalid. - [...] matches any character inside the brackets. Character sequences can also specify ranges of characters, as ordered by Unicode, so e.g. [0-9] specifies any character between 0 and 9 inclusive. An unclosed bracket is invalid. - [!...] is the negation of [...], i.e. it matches any characters not in the brackets. - The metacharacters ?, *, [, ] can be matched by using brackets (e.g. [?]). When a ] occurs immediately following [ or [! then it is interpreted as being part of, rather then ending, the character set, so ] and NOT ] can be matched by []] and [!]] respectively. The - character can be specified inside a character sequence pattern by placing it at the start or the end, e.g. [abc-].  (required)
```

### vergecloud cdn rate-limiting rules delete

Delete Rate limiting's rule

```text
vergecloud cdn rate-limiting rules delete <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn rate-limiting rules get

Get Rate limiting's rule information

```text
vergecloud cdn rate-limiting rules get <domain> <id>
```

### vergecloud cdn rate-limiting rules list

Get Rate limiting rules

```text
vergecloud cdn rate-limiting rules list <domain> [flags]

      --order-by string     
      --order-type string   
      --page int            Set the desired page number
      --per-page int        Set how many items returned per page
      --search string       Search term
```

### vergecloud cdn rate-limiting rules update

Update the Rate limiting's rule

```text
vergecloud cdn rate-limiting rules update <domain> <id> [flags]

      --action string                 Action (one of: challenge, block)
      --action-details string         Action details (JSON)
      --allowed-methods stringArray   Allowed methods (one of: POST, GET, PUT, HEAD, DELETE, OPTIONS) (repeatable)
      --block-duration int            Block duration
      --burst int                     Burst
  -d, --data string                   Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string            Description
      --exclude-sources stringArray   Exclude sources (repeatable)
      --is-enabled true|false         Enabled (one of: true, false)
      --rate int                      Rate
      --time-duration int             Time duration
      --url-pattern string            - ? matches any single character. - * matches any (possibly empty) sequence of characters. - ** matches the current directory and arbitrary subdirectories. This sequence must form a single path component, so both **a and b** are invalid and will result in an error. A sequence of more than two consecutive * characters is also invalid. - [...] matches any character inside the brackets. Character sequences can also specify ranges of characters, as ordered by Unicode, so e.g. [0-9] specifies any character between 0 and 9 inclusive. An unclosed bracket is invalid. - [!...] is the negation of [...], i.e. it matches any characters not in the brackets. - The metacharacters ?, *, [, ] can be matched by using brackets (e.g. [?]). When a ] occurs immediately following [ or [! then it is interpreted as being part of, rather then ending, the character set, so ] and NOT ] can be matched by []] and [!]] respectively. The - character can be specified inside a character sequence pattern by placing it at the start or the end, e.g. [abc-]. 
```

### vergecloud cdn rate-limiting settings

Manage settings

### vergecloud cdn rate-limiting settings get

Get Rate limiting settings

```text
vergecloud cdn rate-limiting settings get <domain>
```

### vergecloud cdn rate-limiting settings update

Update domain's Rate limiting configuration

```text
vergecloud cdn rate-limiting settings update <domain> [flags]

  -d, --data string                   Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --ddos-detection true|false     Ddos detection (one of: true, false)
      --exclude-sources stringArray   Exclude sources (repeatable)
```

## vergecloud cdn reports

Manage reports

### vergecloud cdn reports attacks

Manage attacks

### vergecloud cdn reports attacks attackers

Get list of attackers information

```text
vergecloud cdn reports attacks attackers <domain> [flags]

      --period string   Select period -ending now- for report.
```

### vergecloud cdn reports attacks get

Get report of attacks

```text
vergecloud cdn reports attacks get <domain> [flags]

      --period string   Select period -ending now- for report.
```

### vergecloud cdn reports attacks list

Get list of attacks details

```text
vergecloud cdn reports attacks list <domain> [flags]

      --page int        Set the desired page number
      --per-page int    Set how many items returned per page
      --period string   Select period -ending now- for report.
```

### vergecloud cdn reports attacks map

Get geo-map of attacks

```text
vergecloud cdn reports attacks map <domain> [flags]

      --period string   Select period -ending now- for report.
```

### vergecloud cdn reports attacks uri

Get list of URLs under attack

```text
vergecloud cdn reports attacks uri <domain> [flags]

      --period string   Select period -ending now- for report.
```

### vergecloud cdn reports dns

Manage dns

### vergecloud cdn reports dns geo

Get DNS requests as geo-map

```text
vergecloud cdn reports dns geo <domain> [flags]

      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports dns requests

Get DNS requests report

```text
vergecloud cdn reports dns requests <domain> [flags]

      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports domains

Manage domains

### vergecloud cdn reports domains download

Get CSV file containing the domains report

```text
vergecloud cdn reports domains download
```

### vergecloud cdn reports error-logs

Get list of errors

```text
vergecloud cdn reports error-logs <domain> [flags]

      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports error-logs chart

Get chart view of errors

```text
vergecloud cdn reports error-logs chart <domain> [flags]

      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports response-time

Manage response time

### vergecloud cdn reports response-time list

Get response time report

```text
vergecloud cdn reports response-time list <domain> [flags]

      --filter-subdomain string   
      --period string             Select period -ending now- for report.
      --since string              
      --until string              
```

### vergecloud cdn reports status

Manage status

### vergecloud cdn reports status list

Get status codes pie chart

```text
vergecloud cdn reports status list <domain> [flags]

      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports status summary

Get an overview of status codes pie chart

```text
vergecloud cdn reports status summary <domain> [flags]

      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports traffics

Manage traffics

### vergecloud cdn reports traffics map

Get traffic as geo-map

```text
vergecloud cdn reports traffics map <domain> [flags]

      --filter-subdomain string   
      --period string             Select period -ending now- for report.
      --since string              
      --until string              
```

### vergecloud cdn reports traffics saved

Get traffic saved to total pie chart

```text
vergecloud cdn reports traffics saved <domain> [flags]

      --filter-subdomain string   
      --period string             Select period -ending now- for report.
      --since string              
      --until string              
```

### vergecloud cdn reports traffics total

Get traffic report for domain

```text
vergecloud cdn reports traffics total <domain> [flags]

      --filter-subdomain string   
      --period string             Select period -ending now- for report.
      --since string              
      --until string              
```

### vergecloud cdn reports transport-layer-proxies

Manage transport layer proxies

### vergecloud cdn reports transport-layer-proxies traffics

Get traffic report for transport layer proxy

```text
vergecloud cdn reports transport-layer-proxies traffics <domain> <transportlayerproxyid> [flags]

      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports visitors

Manage visitors

### vergecloud cdn reports visitors high-request-ips

Get report of IPs with highest number of requests

```text
vergecloud cdn reports visitors high-request-ips <domain> [flags]

      --page int        Set the desired page number
      --per-page int    Set how many items returned per page
      --period string   Select period -ending now- for report.
      --since string    
      --until string    
```

### vergecloud cdn reports visitors list

Get report of visitors for domain

```text
vergecloud cdn reports visitors list <domain> [flags]

      --filter-subdomain string   
      --period string             Select period -ending now- for report.
      --since string              
      --until string              
```

## vergecloud cdn response-transforms

Manage response transforms

### vergecloud cdn response-transforms create

Create a response transform preset

```text
vergecloud cdn response-transforms create <domain> [flags]

  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string   Description
      --name string          Name (required)
      --seq int              Priority of the preset within the domain; higher values are applied first (required)
      --transforms string    Transforms (JSON) (required)
```

### vergecloud cdn response-transforms delete

Delete a response transform preset

```text
vergecloud cdn response-transforms delete <domain> <responsetransform> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn response-transforms get

Get one response transform preset by id

```text
vergecloud cdn response-transforms get <domain> <responsetransform>
```

### vergecloud cdn response-transforms list

List response transform presets for the domain

```text
vergecloud cdn response-transforms list <domain> [flags]

      --name string    Filter response transform presets by name (substring match)
      --page int       Set the desired page number
      --per-page int   Set how many items returned per page
```

### vergecloud cdn response-transforms update

Update a response transform preset

```text
vergecloud cdn response-transforms update <domain> <responsetransform> [flags]

  -d, --data string          Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string   Description
      --name string          Name
      --seq int              Priority of the preset within the domain; higher values are applied first
      --transforms string    Transforms (JSON)
```

## vergecloud cdn smart-checker

Manage smart checker

### vergecloud cdn smart-checker create

Create new smart checker

```text
vergecloud cdn smart-checker create <domain>
```

### vergecloud cdn smart-checker latest

Show the latest smart checker for given domain

```text
vergecloud cdn smart-checker latest <domain>
```

### vergecloud cdn smart-checker list

Show list of smart checkers for given domain

```text
vergecloud cdn smart-checker list <domain> [flags]

      --page int       Set the desired page number
      --per-page int   Set how many items returned per page
```

## vergecloud cdn ssl

Manage ssl

### vergecloud cdn ssl cert

Manage cert

### vergecloud cdn ssl cert create

Upload Certificate

```text
vergecloud cdn ssl cert create <domain> [flags]

      --certificate string    (path to a file)
      --private-key string    (path to a file)
```

### vergecloud cdn ssl cert delete

Delete an unused customer certificate

```text
vergecloud cdn ssl cert delete <domain> <certificateid> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn ssl cert get

Get details of an issued certificate

```text
vergecloud cdn ssl cert get <domain> <certificateid> [flags]

      --show-private-key[=true|false]   Indicates whether the private key should be included in the response. If set to true, the private key will be permanently removed, and it will no longer be accessible or viewable. Ensure you store the key securely for future use
```

### vergecloud cdn ssl cert issue

Request for SSL Certificate Issuance

```text
vergecloud cdn ssl cert issue <domain>
```

### vergecloud cdn ssl cert list

Get all certificates

```text
vergecloud cdn ssl cert list <domain> [flags]

      --types stringArray   Filter certificates by types (repeatable)
```

### vergecloud cdn ssl cert order

Manage order

### vergecloud cdn ssl cert order list

Get the history of managed certificate orders of one type (edge by default)

```text
vergecloud cdn ssl cert order list <domain> [flags]

      --type string   
```

### vergecloud cdn ssl cert order retry

Retry a previously `killed` order

```text
vergecloud cdn ssl cert order retry <domain>
```

### vergecloud cdn ssl cert revoke

Revoke a server certificate

```text
vergecloud cdn ssl cert revoke <domain> <certificateid>
```

### vergecloud cdn ssl get

Get SSL settings

```text
vergecloud cdn ssl get <domain>
```

### vergecloud cdn ssl update

Update domain's SSL settings

```text
vergecloud cdn ssl update <domain> [flags]

      --certificate string              a user uploaded certificate's uuid or managed
      --certificate-key-type string     Certificate key type (one of: rsa, ec)
  -d, --data string                     Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --fingerprint-status true|false   Whether Domain is using fingerprint or not (one of: true, false)
      --hsts-max-age string             HSTS max age directive (one of: 1mo, 2mo, 3mo, 4mo, 5mo, 6mo, 12mo, 24mo)
      --hsts-preload true|false         HSTS preload (one of: true, false)
      --hsts-status true|false          Whether HSTS is enabled (one of: true, false)
      --hsts-subdomain true|false       HSTS subdomain (one of: true, false)
      --https-redirect true|false       HTTPS redirect (one of: true, false)
      --quic-status true|false          Whether QUIC is enabled (one of: true, false)
      --replace-http true|false         Replace HTTP with HTTPs in HTML and JS sources (one of: true, false)
      --ssl-status true|false           Whether Domain is using ssl module or not (one of: true, false)
      --tls-version string              Minimum version of TLS. Empty ('') means default. (one of: TLSv1, TLSv1.1, TLSv1.2, TLSv1.3)
      --verify-sni true|false           When true, verify that the TLS SNI matches the requested hostname (one of: true, false)
```

## vergecloud cdn transport-layer-proxy

Manage transport layer proxy

### vergecloud cdn transport-layer-proxy create

Create new transport layer proxy

```text
vergecloud cdn transport-layer-proxy create <domain> [flags]

      --app-name string                  App name (required)
      --balance-algorithm string         Balance algorithm (one of: roundrobin, leastconn, source) (required)
  -d, --data string                      Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string               Description
      --domain string                    Domain (required)
      --firewall-default-action string   Firewall default action (one of: allow, deny) (required)
      --firewalls string                 Firewalls (JSON)
      --ip string                        IP
      --port int                         Port
      --proxy-protocol string            Proxy protocol (one of: off, send-proxy, send-proxy-v2) (required)
      --servers string                   Servers (JSON)
```

### vergecloud cdn transport-layer-proxy delete

Delete a transport layer proxy

```text
vergecloud cdn transport-layer-proxy delete <domain> <transportlayerproxyid> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn transport-layer-proxy get

Show a transport layer proxy's details based on given id

```text
vergecloud cdn transport-layer-proxy get <domain> <transportlayerproxyid>
```

### vergecloud cdn transport-layer-proxy list

Show list of transport layer proxies for given domain

```text
vergecloud cdn transport-layer-proxy list <domain> [flags]

      --page int       Set the desired page number
      --per-page int   Set how many items returned per page
```

### vergecloud cdn transport-layer-proxy update

Update a transport layer proxy

```text
vergecloud cdn transport-layer-proxy update <domain> <transportlayerproxyid> [flags]

      --app-name string                  App name (required)
      --balance-algorithm string         Balance algorithm (one of: roundrobin, leastconn, source) (required)
  -d, --data string                      Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string               Description
      --firewall-default-action string   Firewall default action (one of: allow, deny)
      --firewalls string                 Firewalls (JSON)
      --proxy-protocol string            Proxy protocol (one of: off, send-proxy, send-proxy-v2) (required)
      --servers string                   Servers (JSON)
```

## vergecloud cdn waf

Manage waf

### vergecloud cdn waf global

Manage global

### vergecloud cdn waf global list

Get WAF presets

```text
vergecloud cdn waf global list
```

### vergecloud cdn waf global show-package

Get WAF package details

```text
vergecloud cdn waf global show-package <packageid> [flags]

      --include string   Pass locked to also list the rules that can't be switched off, and to get the locked field on every rule. 
```

### vergecloud cdn waf global show-package-rules

Get WAF package rules details

```text
vergecloud cdn waf global show-package-rules <packageid> [flags]

      --id int           WAF package ruleset rule id
      --include string   Pass locked to also list the rules that can't be switched off, and to get the locked field on every rule. 
      --page int         Set the desired page number
      --per-page int     Set how many items returned per page
```

### vergecloud cdn waf packages

Manage packages

### vergecloud cdn waf packages create

Add new WAF package to domain

```text
vergecloud cdn waf packages create <domain> [flags]

  -d, --data string   Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --id string     ID (required)
```

### vergecloud cdn waf packages delete

Delete WAF package from domain

```text
vergecloud cdn waf packages delete <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn waf packages get

Get WAF package information

```text
vergecloud cdn waf packages get <domain> <id> [flags]

      --include string   Pass locked to also list the rules that can't be switched off, and to get the locked field on every rule. 
```

### vergecloud cdn waf packages list

Get WAF packages

```text
vergecloud cdn waf packages list <domain> [flags]

      --available[=true|false]   
```

### vergecloud cdn waf packages reprioritize

Change priority of WAF packages

```text
vergecloud cdn waf packages reprioritize <domain> [flags]

      --after-package-id string    ID of the package you want to be prior to the selected package
      --before-package-id string   ID of the package you want to follow the selected package
  -d, --data string                Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --package-id string          ID of the package you want to move (required)
```

### vergecloud cdn waf packages rulesets

Manage rulesets

### vergecloud cdn waf packages rulesets reset

Reset disabled rules for one ruleset to package defaults

```text
vergecloud cdn waf packages rulesets reset <domain> <id> <ruleset> [flags]

      --include string   Pass locked to also list the rules that can't be switched off, and to get the locked field on every rule. 
```

### vergecloud cdn waf packages update

Update the WAF package

```text
vergecloud cdn waf packages update <domain> <id> [flags]

  -d, --data string                     Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --disabled-rules stringArray      It will be filled by default disabled rules when it's not provided (repeatable)
      --disabled-rulesets stringArray   It will be filled by default disabled rulesets when it's not provided (repeatable)
      --include string                  Pass locked to also list the rules that can't be switched off, and to get the locked field on every rule. 
      --is-enabled true|false           Enabled (one of: true, false)
      --params string                   parameters of the package (JSON)
      --params-schema string            JSON-schema of parameters of the package (JSON)
      --provider string                 Provider (JSON)
```

### vergecloud cdn waf reprioritize

Change priority of WAF rules

```text
vergecloud cdn waf reprioritize <domain> [flags]

      --after-rule-id string    ID of the rule you want to be prior to the selected rule
      --before-rule-id string   ID of the rule you want to follow the selected rule
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --rule-id string          ID of the rule you want to move (required)
```

### vergecloud cdn waf rules

Manage rules

### vergecloud cdn waf rules create

Create new WAF rule

```text
vergecloud cdn waf rules create <domain> [flags]

      --action string           Action (one of: protect, passthrough)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string      Description
      --exceptions string       WAF rules to exclude for requests that match a passthrough rule, on top of the ones the package already disables. The other WAF rules still apply. On a passthrough rule, an empty list bypasses the whole WAF, and an entry without any ids or rulesets excludes nothing more, so the WAF stays on. A protect rule can't have exceptions. A locked rule can't be newly added, and neither can a ruleset that has a locked rule and lists no unlocked rule. (JSON)
      --is-enabled true|false   Enabled (one of: true, false)
      --sources stringArray     Sources (repeatable)
      --url-pattern string      - ? matches any single character. - * matches any (possibly empty) sequence of characters. - ** matches the current directory and arbitrary subdirectories. This sequence must form a single path component, so both **a and b** are invalid and will result in an error. A sequence of more than two consecutive * characters is also invalid. - [...] matches any character inside the brackets. Character sequences can also specify ranges of characters, as ordered by Unicode, so e.g. [0-9] specifies any character between 0 and 9 inclusive. An unclosed bracket is invalid. - [!...] is the negation of [...], i.e. it matches any characters not in the brackets. - The metacharacters ?, *, [, ] can be matched by using brackets (e.g. [?]). When a ] occurs immediately following [ or [! then it is interpreted as being part of, rather then ending, the character set, so ] and NOT ] can be matched by []] and [!]] respectively. The - character can be specified inside a character sequence pattern by placing it at the start or the end, e.g. [abc-]. 
```

### vergecloud cdn waf rules delete

Delete WAF rule

```text
vergecloud cdn waf rules delete <domain> <id> [flags]

  -y, --yes[=true|false]   Do not ask for confirmation
```

### vergecloud cdn waf rules get

Get WAF rule information

```text
vergecloud cdn waf rules get <domain> <id>
```

### vergecloud cdn waf rules list

Get WAF Rules

```text
vergecloud cdn waf rules list <domain> [flags]

      --order-by string     
      --order-type string   
      --page int            Set the desired page number
      --per-page int        Set how many items returned per page
      --search string       Search term
```

### vergecloud cdn waf rules update

Update the WAF rule

```text
vergecloud cdn waf rules update <domain> <id> [flags]

      --action string           Action (one of: protect, passthrough)
  -d, --data string             Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --description string      Description
      --exceptions string       WAF rules to exclude for requests that match a passthrough rule, on top of the ones the package already disables. The other WAF rules still apply. On a passthrough rule, an empty list bypasses the whole WAF, and an entry without any ids or rulesets excludes nothing more, so the WAF stays on. A protect rule can't have exceptions. A locked rule can't be newly added, and neither can a ruleset that has a locked rule and lists no unlocked rule. (JSON)
      --is-enabled true|false   Enabled (one of: true, false)
      --sources stringArray     Sources (repeatable)
      --url-pattern string      - ? matches any single character. - * matches any (possibly empty) sequence of characters. - ** matches the current directory and arbitrary subdirectories. This sequence must form a single path component, so both **a and b** are invalid and will result in an error. A sequence of more than two consecutive * characters is also invalid. - [...] matches any character inside the brackets. Character sequences can also specify ranges of characters, as ordered by Unicode, so e.g. [0-9] specifies any character between 0 and 9 inclusive. An unclosed bracket is invalid. - [!...] is the negation of [...], i.e. it matches any characters not in the brackets. - The metacharacters ?, *, [, ] can be matched by using brackets (e.g. [?]). When a ] occurs immediately following [ or [! then it is interpreted as being part of, rather then ending, the character set, so ] and NOT ] can be matched by []] and [!]] respectively. The - character can be specified inside a character sequence pattern by placing it at the start or the end, e.g. [abc-]. 
```

### vergecloud cdn waf settings

Manage settings

### vergecloud cdn waf settings get

Get WAF configuration

```text
vergecloud cdn waf settings get <domain>
```

### vergecloud cdn waf settings update

Configure WAF module of the domain

```text
vergecloud cdn waf settings update <domain> [flags]

  -d, --data string            Whole JSON request body, @file, or @- for stdin; other flags override its fields
      --log-redaction string   Log redaction (JSON)
      --mode string            Mode (one of: off, detect, protect)
```
