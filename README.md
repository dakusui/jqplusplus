# jq++

A project that productizes the [jq-front](https://github.com/dakusui/jq-front).
jq-front is a simple utility that extends JSON files with file- and node-level inheritance and expression evaluation, making it easier to create reusable and dynamic JSON-based configurations.

This project follows the standard Go project layout.

> [!NOTE]
> 📄 **Forthcoming in IEEE Software**
>
> A feature article on JSON++ and jq++ has been accepted for publication in
> [IEEE Software](https://www.computer.org/csdl/magazine/so):
>
> Hiroshi Ukai, "JSON++ in Practice: An Experience Report on Lightweight Configuration Reuse,"
> *IEEE Software*. DOI: [10.1109/MS.2026.3733477](https://doi.org/10.1109/MS.2026.3733477)

## Installation

### Prerequisites

- Go 1.24.5 or later (see [go.mod](go.mod) for the exact version requirement)
- Make (optional, for using the Makefile)

### Download a prebuilt binary

Each release attaches prebuilt binaries for common platforms. Grab the one for
your OS/arch from the [Releases page](https://github.com/dakusui/jqplusplus/releases),
rename it to `jq++`, `chmod +x` it, and put it on your `PATH`.

### Install from Source

The easiest way to install `jqplusplus` is using `go install`:

```sh
go install github.com/dakusui/jqplusplus/cmd/jqplusplus@latest && jqplusplus
```

This will install the `jqp++` binary to `$GOPATH/bin` or `$GOBIN` (if set). Make sure this directory is in your `PATH`.

### Build from Source

Clone the repository:

```sh
git clone https://github.com/dakusui/jqplusplus.git
cd jqplusplus
```

Then build using Make:

```sh
make build
```

This will create the executable as `bin/jq++`.

Alternatively, build directly with Go:

```sh
go build -o bin/jq++ ./cmd/jqplusplus
```

### Adding to PATH

After building, you can add the `bin` directory to your PATH, or copy the binary to a directory already in your PATH:

```sh
# Option 1: Add bin directory to PATH (add to ~/.bashrc, ~/.zshrc, etc.)
export PATH="$PATH:$(pwd)/bin"

# Option 2: Copy to a directory in PATH (e.g., /usr/local/bin)
sudo cp bin/jq++ /usr/local/bin/
```

## Usage Example


Let's prepare files, `name.json` and `greeting.json`, from which you want to create a new JSON by extending them.

```shell script
$ echo '{"yourname":"Mark"}' > name.json
$ cat name.json
{"yourname":"Mark"}

$ echo '{"greeting":"Hello"}' > greeting.json
$ cat greeting.json
{"greeting":"Hello"}
```

Then create a file that extends them.

```shell script
$ echo '{
    "$extends": ["greeting.json", "name.json"],
    "sayHello": "eval:string:refexpr(\".greeting\") + \", \" + refexpr(\".yourname\") + \". Today is \" + (now|todate) + \". How are you doing?\""
  }' > sayHello.json
```

Now, let's try jq++.
```shell script
$ jq++ sayHello.json
{
  "yourname": "Mark",
  "greeting": "Hello",
  "sayHello": "Hello, Mark. Today is 2026-03-21T17:57:25Z. How are you doing?"
}
$
```
Doesn't it seem useful? Have fun!

### Reading from stdin

If no files are given, `jq++` reads from stdin. Stdin has no filename, so it is
parsed as **JSON by default**. To feed YAML (or any other supported format) via
stdin, tell `jq++` the type with `-t` / `--input`:

```shell script
$ echo 'greeting: Hello' | jq++ --input yaml
{
  "greeting": "Hello"
}

$ echo 'greeting: Hello' | jq++ -t yaml   # short form; -t=yaml also works
```

Supported types match the recognized file extensions: `json`, `yaml`/`yml`,
`toml`, `json5`, `hocon`/`conf`, and their `++` variants. The flag only applies
to stdin — input from files is detected by its extension, so passing `-t`
together with file arguments is an error.

### Several documents and several files

`jq++` prints one JSON value per input document. A YAML input, from a file or
from stdin, may hold several documents separated by `---`, as a Kubernetes
bundle does; each non-empty document is evaluated on its own and printed in
order. Empty documents, such as the one after a trailing `---`, are skipped.
Several files are printed one after another in the same way:

```shell script
$ printf 'a: 1\n---\nb: 2\n' | jq++ --input yaml
{
  "a": 1
}
{
  "b": 2
}
```

An input document cannot see the local nodes or values of the other documents
of the same input. If one fails, `jq++` names the input and the number of the
document, after printing the values of the documents before it.

### Documents whose root is not an object

The root of a document may be a value of any kind, not only an object: a
top-level list, a string, a number, a boolean, or `null`. It means what the
same value means anywhere else in a document, so objects inside a top-level
list can use `$extends`, and a top-level `eval:` string is evaluated:

```shell script
$ echo '"eval:array:[1, 2] | map(. * 10)"' > list.json++
$ jq++ list.json++
[
  10,
  20
]
```

`$local` and `$extends` or `$includes` at the root are keys of a root object,
so a document whose root is not an object has none of them. A file pulled in
by `$extends` or `$includes` must still have an object root.

### YAML in, YAML out with `yq++`

`yq++` is a YAML front-end for `jq++`: it runs `jq++` and emits its output,
unchanged, as YAML. Because its job is YAML, stdin is treated as YAML by
default (no `-t` needed):

```shell script
$ yq++ config.yaml++          # resolve a YAML file, emit YAML
$ yq++ < config.yaml          # same, from stdin
```

`yq++` emits one YAML document per value `jq++` prints, each starting with
`---`. A multi-document input, such as a Kubernetes bundle, and several input
files therefore come out as a YAML stream with one document per input
document, in order:

```shell script
$ yq++ deployment.yaml++ service.yaml++ > bundle.yaml
```

`yq++` requires either `ruby` or `python3` (with PyYAML) to emit YAML.

Keys that start with `_` are emitted like any other key. A value that is needed
only while expressions are evaluated belongs in a local node, which never
reaches the output, and is read with `reflocal`:

```yaml
$local:
  port: 8080
url: 'eval:string:"http://h:" + (reflocal(["port"]) | tostring)'
```

`yq++` emits `url: http://h:8080`.

## Project Structure

- `cmd/jqplusplus/main.go`: Application entry point
- `internal/`: Private application and library code
- `pkg/`: Public libraries (if any)
- `go.mod`, `LICENSE`, `README.md`, `Makefile`: Project metadata and configuration

## Building and Running

To build the main application:

```sh
make build
```

This will create the executable as `bin/jq++`.

To run the program:

```sh
./bin/jq++
```

Or run directly without building:

```sh
make run
``` 
## Project Dependencies

* `xmllint`: On Ubuntu, do `sudo apt install libxml2-utils`