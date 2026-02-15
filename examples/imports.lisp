;; Example: Go-like imports in LispGo
;;
;; (import "pkg") loads a Go stdlib package, making its functions
;; available as pkg/Name. Auto-import also works — you can use
;; fmt/Sprintf without an explicit import.

;; Explicit imports — recommended for clarity and fail-fast validation
(import "fmt" "strings" "strconv" "math" "os" "crypto/sha256")

;; Using imported packages
(println (fmt/Sprintf "Hello from %s!" "LispGo"))

;; strings
(println (strings/ToUpper "hello world"))
(println (strings/Join ["foo" "bar" "baz"] ", "))

;; strconv
(println (str "The answer is: " (strconv/Itoa 42)))

;; math
(println (str "Pi = " (fmt/Sprintf "%.4f" math/Pi)))
(println (str "sqrt(2) = " (fmt/Sprintf "%.4f" (math/Sqrt 2.0))))

;; crypto/sha256 (explicitly imported above)
(let [hash (sha256/Sum256 "hello")]
  (println (str "SHA256(hello) = " hash)))

;; Auto-import still works — no import needed for encoding/json
(let [data (json/Marshal {"name" "LispGo" "version" 1})]
  (println (str "JSON: " data)))

;; os (environment)
(println (str "HOME = " (os/Getenv "HOME")))

(println "All imports working!")
