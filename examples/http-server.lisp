;; Simple HTTP server test
(def mux (http/NewServeMux))

(.HandleFunc mux "/hello"
  (fn [w r]
    (fmt/Fprint w "Hello from LispGo!")))

(.HandleFunc mux "/greet/"
  (fn [w r]
    (let [path (.Path (.URL r))
          name (strings/TrimPrefix path "/greet/")]
      (fmt/Fprintf w "Hello, %s!" name))))

(println "Starting HTTP server on :9999...")
(http/ListenAndServe ":9999" mux)
