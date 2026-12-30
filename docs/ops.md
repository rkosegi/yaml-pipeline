<h1>abort</h1>

  AbortOp can be used to abort execution


<h3>Arguments</h3>
  - <code>message</code>
  The reason of abort

<h3>Examples</h3>

- Abort execution unconditionally

```yaml
  abort:
    message: Pipeline aborted
```

- Abort execution when data in the specific path, in the tree is not equal to some value

```yaml
  abort:
    message: Pipeline aborted
  when: '{{ not (eq 1502 .result.code) }}'
```


<h1>call</h1>

  Call is used to invoke named action, previously defined using DefineOp


<h3>Arguments</h3>
  - <code>args</code>
  Arguments to be passed to callable.
Leaf values are recursively templated just before call is executed.

  - <code>argsFrom</code>
  When specified, this is a path within the global data where to take arguments from.
This takes precedence over "args" which are ignored.

  - <code>argsPath</code>
  ArgsPath is optional path within the global data where arguments are stored prior to execution. When omitted, then default value of "args" is assumed. Note that passing arguments to nested callable is only possible if path is different, otherwise inner's arguments will overwrite outer's one. Template is accepted as possible value.

  - <code>name</code>
  Name is name of callable previously registered using DefineOp.
Attempt to use name that was not registered will result in error.
Template is supported

<h3>Examples</h3>

- Invoke callable "notify" (registered using define), arguments are templated and made available to it under "args"

```yaml
  call:
    args:
      recipient: ops@acme.tld
      subject: Build {{ .build.id }} finished
    name: notify
```

- Invoke callable "process-job" with arguments taken from data tree at "jobs.current", callable will see them under "job" instead of default "args"

```yaml
  call:
    argsFrom: jobs.current
    argsPath: job
    name: process-job
```


<h1>define</h1>

  DefineOp can be used to define the ActionSpec and later recall it by name via CallOp.
Attempt to define name that was defined before will result in an error.


<h3>Arguments</h3>
  - <code>action</code>
  Action specification

  - <code>name</code>
  Name that will be used for registration

<h3>Examples</h3>

- Define reusable action "notify" that can be later invoked using call, arguments passed by caller are available under "args"

```yaml
  define:
    action:
      log:
        message: 'Notifying {{ .args.recipient }}: {{ .args.subject }}'
    name: notify
```


<h1>env</h1>

  This op is used to import OS environment variables into data


<h3>Arguments</h3>
  - <code>exclude</code>
  Optional regexp which defines what to exclude.
Only item names NOT matching this regexp are added into data document.
Exclusion is considered after inclusion regexp is processed.

  - <code>include</code>
  Optional regexp which defines what to include.
Only item names matching this regexp are added into data document.

  - <code>path</code>
  Optional path within data tree under which "Env" container will be put. When omitted, then "Env" goes to root of data.

<h3>Examples</h3>

- Import all OS environment variables into "Env" container in the root of data

```yaml
  env: {}
```

- Import only variables starting with "APP_", except secrets, into "config.Env"

```yaml
  env:
    exclude: ^APP_SECRET
    include: ^APP_
    path: config
```


<h1>exec</h1>

  Executes external program using OS's exec


<h3>Arguments</h3>
  - <code>args</code>
  Optional arguments for program

  - <code>dir</code>
  Program's working directory

  - <code>program</code>
  Program to execute

  - <code>saveExitCodeTo</code>
  Path within the global data where to set exit code.

  - <code>stderr</code>
  Where to store program's stderr upon completion.
Any error occurred during write will result in error.

  - <code>stdout</code>
  Where to store program's stdout upon completion.
Any error occurred during write will result in error.

  - <code>validExitCodes</code>
  List of exit codes that are assumed to be valid

<h3>Examples</h3>

- Get short hash of current git commit and capture it into data tree at "git.commit"

```yaml
  exec:
    args:
      - rev-parse
      - --short
      - HEAD
    program: git
    stdout:
      tree: git.commit
```

- Run build in given directory, write stdout to file, append stderr to another file, treat exit code 2 as success and store actual exit code into data tree

```yaml
  exec:
    args:
      - build
    dir: /src/app
    program: make
    saveExitCodeTo: build.exitCode
    stderr:
      append: true
      file: build-errors.log
    stdout: build.log
    validExitCodes:
      - 0
      - 2
```


<h1>export</h1>

  Exports data in desired format from the data tree


<h3>Arguments</h3>
  - <code>file</code>
  File to export data onto

  - <code>format</code>
  Format of output file

  - <code>path</code>
  Path within data tree pointing to dom.Node to export. Empty path denotes whole document.
If path does not resolve, then empty document will be exported.
If output format is "text" then path must point to leaf.
Any other output format must point to dom.Container.
If neither of these conditions are met, then it is considered as if path does not resolve at all.

<h3>Examples</h3>

- Export container at "config" into JSON file

```yaml
  export:
    file: out/config.json
    format: json
    path: config
```

- Export whole data tree into YAML file

```yaml
  export:
    file: out/data.yaml
    format: yaml
```

- Export leaf value at "build.version" as plain text

```yaml
  export:
    file: out/VERSION
    format: text
    path: build.version
```


<h1>ext</h1>

  ExtOp invokes extension function, previously registered with runtime


<h3>Arguments</h3>
  - <code>args</code>
  holds arguments to be passed to function

  - <code>function</code>
  Name of the function that was registered with the Executor

<h3>Examples</h3>

- Invoke extension function "slack-notify" that was registered with runtime by the host application

```yaml
  ext:
    args:
      channel: '#builds'
      text: Build finished
    function: slack-notify
```


<h1>forEach</h1>

  ForEachOp can be used to repeat actions over list of items.
Those items could be
 * files specified by globbing pattern
 * result of query from data tree (list values)
 * specified strings


<h3>Arguments</h3>
  - <code>action</code>
  Action to perform for every item

  - <code>glob</code>
  Glob is pattern that will be used to match files on file system.
Matched files will be used as iteration items.

  - <code>item</code>
  Item is list of specified strings to iterate over

  - <code>query</code>
  Query is path within the data tree that will be attempted

  - <code>variable</code>
  Variable is name of variable to hold current iteration item.
When omitted, default value of "forEach" will be used

<h3>Examples</h3>

- Import every YAML file from "configs" directory, each under its own key derived from file name

```yaml
  forEach:
    action:
      import:
        file: '{{ .forEach }}'
        mode: yaml
        path: configs.{{ base .forEach | trimSuffix ".yaml" }}
    glob: configs/*.yaml
```

- Export data of each environment into separate file, using custom variable name "env"

```yaml
  forEach:
    action:
      export:
        file: out/{{ .env }}.yaml
        format: yaml
        path: envs.{{ .env }}
    item:
      - dev
      - test
      - prod
    variable: env
```

- Log every item of list at "servers" within data tree

```yaml
  forEach:
    action:
      log:
        message: 'Server: {{ .forEach }}'
    query: servers
```


<h1>html2Dom</h1>

  Allow for conversion of XML/HTML source DOM tree.
This is now deprecated and ImportOp with XML mode should be used instead.


<h3>Arguments</h3>
  - <code>from</code>
  path within the global data to the leaf node where XML source is stored as string

  - <code>layout</code>
  layout defines how HTML data are put into DOM

  - <code>query</code>
  optional xpath expression to use to extract subset from source XML document

  - <code>to</code>
  destination where to put converted document as dom.Container

<h3>Examples</h3>

- Parse HTML source stored as text at "page", select table with id "prices" and put it into "prices" (deprecated, use import with "xml" mode)

```yaml
  html2dom:
    from: page
    query: //table[@id='prices']
    to: prices
```


<h1>http</h1>

  Performs a simple HTTP request.
For more advanced HTTP operations, one can use ExecOp with curl.
In particular, request/response bodies are handled fully in memory, which make this unsuitable for huge data.


<h3>Arguments</h3>
  - <code>bodyFrom</code>
  Where to get request body from

  - <code>encodeAs</code>
  How to encode request body taken from global data tree before sending

  - <code>form</code>
  Multipart form submitted as a HTTP POST request body.
Each key is name of form field. Form is mutually exclusive with bodyFrom

  - <code>headers</code>
  HTTP request headers

  - <code>method</code>
  HTTP method

  - <code>parseAs</code>
  How to parse the response body before storing it to data tree.
When omitted, then body is taken as-is (binary).

  - <code>skipBody</code>
  When true, response body is not read from server, only status/headers.
If not specified, then body is fully read

  - <code>storeTo</code>
  Location within the data tree where to store the result

  - <code>url</code>
  Target resource

  - <code>validStatusCodes</code>
  List of HTTP status codes that are considered valid.
Anything else will cause operation to fail.
When omitted, then any status code is accepted

  - <code>writeTo</code>
  Path to the local file, where response body will be written into.
Only considered when skipBody is not true

<h3>Examples</h3>

- Delete employee using API endpoint, with token stored in env. variable

```yaml
  http:
    headers:
      authentication:
        - '{{ env "API_TOKEN" }}'
    method: DELETE
    url: https://api.acme.tld/hr/v1/employee/1234
    validStatusCodes:
      - 204
```


<h1>import</h1>

  Imports data from file into data tree


<h3>Arguments</h3>
  - <code>file</code>
  File to read data from

  - <code>mode</code>
  How to parse the file before the import takes place

  - <code>path</code>
  Path at which to import the data.

  - <code>xml</code>
  XML/HTML loading options

<h3>Examples</h3>

- Import YAML file into data tree at "config"

```yaml
  import:
    file: config.yaml
    mode: yaml
    path: config
```

- Read content of file as-is into leaf at "build.version"

```yaml
  import:
    file: VERSION
    mode: text
    path: build.version
```

- Import HTML file and keep only table with id "prices"

```yaml
  import:
    file: page.html
    mode: xml
    path: page
    xml:
      query: //table[@id='prices']
```


<h1>jsonSchema</h1>

  Parse JSON schema from provided file and set it into global data tree at given path.
Schema is validated first, then it is stored in normalized form, where local references are expanded:
 - every "$ref" that points into the same document ("#" or "#/..." JSON pointer) is replaced by content of referenced node, chained references are followed
 - keywords placed next to "$ref" take precedence over those from referenced node, e.g. local "description" overrides referenced one
 - recursive reference is expanded once, then it is left as "$ref"
 - references to other documents, anchors ("#name"), unresolvable references and content of "const", "default", "enum" and "examples" are left untouched
 - "$defs" are preserved (and expanded as well)


<h3>Arguments</h3>
  - <code>file</code>
  Path to the file with JSON schema to parse

  - <code>storeTo</code>
  Path to location within the data, where result of operation is stored upon success


<h1>log</h1>

  LogOp just logs message to logger


<h3>Arguments</h3>
  - <code>message</code>
  Message to log

<h3>Examples</h3>

- Log message, rendered using data tree

```yaml
  log:
    message: Deploying version {{ .build.version }} to {{ .env }}
```


<h1>loop</h1>

  LoopOp is similar to ForEach, but it also has initial and post actions


<h3>Arguments</h3>
  - <code>action</code>
  Action is action that is executed every loop iteration

  - <code>init</code>
  Init is called just before any loop execution takes place

  - <code>postAction</code>
  PostAction is action that is executed after every loop iteration.
This is right place to modify loop variables, such as incrementing counter

  - <code>test</code>
  Test is condition that is tested before each iteration.
When evaluated to true, execution will proceed with next iteration, false terminates loop immediately

<h3>Examples</h3>

- Repeat action 3 times, using counter "i" that is initialized by init and incremented by postAction

```yaml
  loop:
    action:
      log:
        message: Iteration {{ .i }}
    init:
      set:
        data:
          i: 0
    postAction:
      template:
        parseAs: int64
        path: i
        template: '{{ add .i 1 }}'
    test: '{{ lt (int .i) 3 }}'
```


<h1>patch</h1>

  PatchOp performs RFC6902-style patch on global data document.


<h3>Arguments</h3>
  - <code>from</code>
  Path used as a source with Copy and Move operations

  - <code>op</code>
  Op is RFC6902 operation

  - <code>path</code>
  Path is used as general path for every operation

  - <code>value</code>
  Value to be used for op. This takes precedence over ValueFrom.

  - <code>valueFrom</code>
  Allow a value to be read from data tree at given path.
 Only considered when Value is not specified

<h3>Examples</h3>

- Delete first item from list "employees" under "hr" element in the root of data

```yaml
  op: remove
  path: /hr/employees/0
```

- Add new item at position 2, to the list "employees" under "hr" element in the root of data

```yaml
  op: add
  path: /hr/employees/2
  value:
    department: Management
    name: Bob
```


<h1>set</h1>

  Sets the data into data tree


<h3>Arguments</h3>
  - <code>data</code>
  Arbitrary data to put into data tree

  - <code>path</code>
  Path at which to put data.
If omitted, then data are merged into root of document

  - <code>render</code>
  Flag indicating use of templating. When true, data are passed through template engine

  - <code>strategy</code>
  Strategy defines how that are handled when conflict during set/add of data occur.

<h3>Examples</h3>

- Set static data into data tree at "config.db"

```yaml
  set:
    data:
      host: localhost
      port: 5432
    path: config.db
```

- Render data using template engine and merge it with existing content at "config"

```yaml
  set:
    data:
      url: https://{{ .env }}.acme.tld
    path: config
    render: true
    strategy: merge
```


<h1>switch</h1>

  SwitchOp allows to choose control path based on expression value


<h3>Arguments</h3>
  - <code>cases</code>
  Case values to match against expression.
Each value is rendered through template engine before comparison.
First matching value terminates loop.

  - <code>default</code>
  Default action to perform when none of cases matched expression

  - <code>expr</code>
  Expression to switch on

<h3>Examples</h3>

- Choose URL based on environment, abort when environment is unknown

```yaml
  switch:
    cases:
      dev:
        set:
          data:
            url: https://dev.acme.tld
      prod:
        set:
          data:
            url: https://acme.tld
    default:
      abort:
        message: Unknown environment
    expr: '{{ .env }}'
```


<h1>templateFile</h1>

  TemplateFileOp can be used to render template from file and write result to output.


<h3>Arguments</h3>
  - <code>file</code>
  Path to file with template

  - <code>output</code>
  Output is path to output file

  - <code>path</code>
  Path is path within the global data where data are read from (must be container). Those data are set to template engine.When omitted, then root of global data is assumed

<h3>Examples</h3>

- Render template file using data at "config.nginx" and write result to output file

```yaml
  templateFile:
    file: templates/nginx.conf.tmpl
    output: out/nginx.conf
    path: config.nginx
```


<h1>template</h1>

  TemplateOp can be used to render value from data at runtime


<h3>Arguments</h3>
  - <code>parseAs</code>
  How to treat rendered text after template engine completes successfully.
t's responsibility of template to produce source that is parseable by chosen mode

  - <code>path</code>
  Path within global data tree where to set result at

  - <code>template</code>
  Template to render

  - <code>trim</code>
  When true, whitespace is trimmed off the value

<h3>Examples</h3>

- Render value from other values in data tree and store it at "user.fullName"

```yaml
  template:
    path: user.fullName
    template: '{{ .user.first }} {{ .user.last }}'
    trim: true
```

- Render YAML source and parse it into container at "deployment"

```yaml
  template:
    parseAs: yaml
    path: deployment
    template: |
      replicas: {{ mul .scale 2 }}
      image: {{ .image }}
```

- Render template that is stored in data tree at "templates.greeting"

```yaml
  template:
    path: greeting
    template:
      ref: templates.greeting
```
