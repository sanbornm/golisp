# LispGo

A Clojure-inspired Lisp that runs on Go. Call any Go standard library function, use third-party Go packages via a `deps.edn` build system, and write concurrent programs with goroutines — all from a Lisp REPL.

```lisp
(import "net/http")

(def mux (http/NewServeMux))

(.HandleFunc mux "/hello"
  (fn [w r]
    (fmt/Fprintf w "Hello from LispGo!")))

(http/ListenAndServe ":8080" mux)
```

## Install

```bash
git clone https://github.com/user/lispgo.git
cd lispgo
go build -ldflags "-X lispgo/pkg/build.SourceDir=$(pwd)" -o lispgo .
```

The `-ldflags` flag bakes the source path into the binary so `lispgo build` can find it later. You can also set the `LISPGO_HOME` environment variable instead.

## Usage

```bash
# Start the REPL
./lispgo

# Run a script
./lispgo examples/hello.lisp

# Evaluate an expression
./lispgo -e '(println (+ 1 2))'

# Build a custom binary with third-party deps
./lispgo build
```

## Language

### Special Forms

| Form | Example |
|---|---|
| `def` | `(def x 42)` |
| `defn` | `(defn greet [name] (str "hi " name))` |
| `fn` | `(fn [x y] (+ x y))` |
| `let` | `(let [a 1 b 2] (+ a b))` |
| `if` | `(if (> x 0) "pos" "non-pos")` |
| `cond` | `(cond (< x 0) "neg" (> x 0) "pos" :else "zero")` |
| `do` | `(do (println "a") (println "b"))` |
| `loop`/`recur` | `(loop [i 0] (when (< i 5) (println i) (recur (+ i 1))))` |
| `quote` | `(quote (1 2 3))` or `'(1 2 3)` |
| `defmacro` | `(defmacro unless [test body] (list 'if test nil body))` |
| `try`/`catch` | `(try (/ 1 0) (catch e (println "err:" e)))` |
| `throw` | `(throw "something went wrong")` |
| `import` | `(import "encoding/json" "net/http")` |

### Built-in Functions

**Arithmetic:** `+` `-` `*` `/` `mod`

**Comparison:** `=` `<` `>` `<=` `>=`

**Collections:**
```lisp
(list 1 2 3)            ; => (1 2 3)
(vec '(1 2 3))          ; => [1 2 3]
(hash-map :a 1 :b 2)    ; => {:a 1 :b 2}
(cons 0 '(1 2))         ; => (0 1 2)
(conj [1 2] 3)          ; => [1 2 3]
(concat [1 2] [3 4])    ; => (1 2 3 4)
(first [1 2 3])         ; => 1
(rest [1 2 3])          ; => (2 3)
(nth [10 20 30] 1)      ; => 20
(count [1 2 3])         ; => 3
(empty? [])             ; => true
(seq [1 2 3])           ; => (1 2 3)
(into [] '(1 2 3))      ; => [1 2 3]
(range 5)               ; => (0 1 2 3 4)
```

**Maps:**
```lisp
(assoc {:a 1} :b 2)     ; => {:a 1 :b 2}
(dissoc {:a 1 :b 2} :a) ; => {:b 2}
(get {:a 1} :a)          ; => 1
(keys {:a 1 :b 2})       ; => (:a :b)
(vals {:a 1 :b 2})       ; => (1 2)
(contains? {:a 1} :a)    ; => true
(merge {:a 1} {:b 2})    ; => {:a 1 :b 2}
```

**Higher-order:**
```lisp
(map inc [1 2 3])                ; => (2 3 4)
(filter even? [1 2 3 4])        ; => (2 4)
(reduce + 0 [1 2 3])            ; => 6
(apply + [1 2 3])               ; => 6
```

**Atoms (mutable state):**
```lisp
(def counter (atom 0))
(deref counter)          ; => 0
(swap! counter inc)      ; => 1
(reset! counter 42)      ; => 42
```

**Concurrency:**
```lisp
(go (fn [] (println "in a goroutine")))
(sleep 1000)  ; sleep 1000ms
```

**Type predicates:** `nil?` `list?` `vector?` `map?` `keyword?` `string?` `number?` `fn?` `symbol?` `sequential?`

**I/O:** `println` `prn` `pr-str` `str` `read-string`

## Go Interop

LispGo can call any function, constant, or variable from ~55 Go standard library packages.

### Calling Functions

Use `package/Function` syntax:

```lisp
(fmt/Sprintf "Hello, %s!" "world")   ; => "Hello, world!"
(strings/ToUpper "hello")            ; => "HELLO"
(strconv/Atoi "42")                  ; => 42
(math/Sqrt 144.0)                    ; => 12.0
(time/Now)                           ; => current time
(json/Marshal {:key "value"})        ; => JSON bytes
```

### Method Calls and Field Access

Use `.MethodName` syntax to call methods on Go values:

```lisp
(def now (time/Now))
(.Format now "2006-01-02")           ; => "2025-02-15"
(.Unix now)                          ; => 1739577600

(def u (url/Parse "https://example.com/path?q=1"))
(.Host u)                            ; => "example.com"
(.Path u)                            ; => "/path"
(.Query u)                           ; => map of query params
```

### Importing Packages

Packages are auto-imported when you reference them. You can also import explicitly:

```lisp
; Explicit import (validates the package exists)
(import "encoding/json" "net/http")

; Auto-import — just use it
(println (strings/Repeat "ha" 3))    ; => "hahaha"
```

### Available Stdlib Packages

archive/tar, archive/zip, bufio, bytes, compress/gzip, compress/zlib, container/list, container/ring, context, crypto/hmac, crypto/md5, crypto/rand, crypto/sha1, crypto/sha256, crypto/sha512, encoding/base64, encoding/binary, encoding/csv, encoding/hex, encoding/json, encoding/pem, encoding/xml, errors, flag, fmt, hash/crc32, hash/fnv, html, html/template, image, image/color, image/jpeg, image/png, io, log, math, math/big, math/rand, mime, net, net/http, net/mail, net/url, os, os/exec, os/signal, path, path/filepath, regexp, runtime, runtime/debug, sort, strconv, strings, sync, text/template, time, unicode, unicode/utf8

## Third-Party Dependencies

LispGo has a Clojure-style `deps.edn` build system. Define Go packages you want to use, run `lispgo build`, and get a custom binary with those packages linked in.

### 1. Create `deps.edn`

```clojure
{:deps {"github.com/robfig/cron/v3" {:version "v3.0.1" :as "cron"}
        "github.com/go-redis/redis/v8" {:version "v8.11.5"}}}
```

- `:version` — Go module version (required)
- `:as` — Lisp prefix alias (optional, defaults to last path segment)

### 2. Build

```bash
lispgo build
```

This creates `.lispgo/bin/lispgo` — a self-contained binary with all your dependencies baked in.

```
  go mod tidy...
  downloading and building deps...
  generating interop bindings...
  compiling binary...
Built .lispgo/bin/lispgo with 2 deps
```

### 3. Use

```bash
.lispgo/bin/lispgo -e '(println (cron/New))'
```

The custom binary has all the same stdlib packages plus your third-party deps. Auto-import works for third-party packages too.

### How It Works

Since Go is compiled, third-party packages must be linked at build time. `lispgo build` creates a temporary Go module workspace, introspects your dependencies using `go/importer` to discover their exported functions/constants/variables, generates registration code, and compiles a new binary. Same approach as xcaddy.

### Source Path Detection

The build command needs to find the lispgo source code. It tries, in order:

1. Path embedded via `-ldflags` at compile time
2. `LISPGO_HOME` environment variable
3. Current directory (if it contains lispgo's `go.mod`)

## MCP Server

LispGo can act as a [Model Context Protocol](https://modelcontextprotocol.io) server, letting AI assistants call Lisp functions as tools.

```lisp
(mcp/tool "greet"
  "Greet someone by name"
  {:name {:type "string" :description "Name to greet" :required true}}
  (fn [params]
    (str "Hello, " (get params "name") "!")))

(mcp/serve "my-server" "1.0.0")
```

## Examples

See the `examples/` directory:

- `hello.lisp` — Hello World
- `imports.lisp` — Go stdlib interop demo
- `http-server.lisp` — HTTP server with routing
- `http-mcp.lisp` — HTTP + MCP server with shared state
