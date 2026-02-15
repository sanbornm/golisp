;; HTTP server + MCP server running together

;; --- Shared state ---
(def notes (atom []))

(defn add-note [title]
  (swap! notes (fn [ns] (conj ns title)))
  title)

(defn list-notes []
  (deref notes))

;; --- HTTP server ---
(def mux (http/NewServeMux))

(.HandleFunc mux "/notes"
  (fn [w r]
    (let [method (.Method r)]
      (cond
        (= method "GET")
        (do
          (.Set (.Header w) "Content-Type" "application/json")
          (let [ns (list-notes)
                parts (map (fn [n] (str "\"" n "\"")) ns)
                json-str (str "[" (strings/Join (vec parts) ",") "]")]
            (fmt/Fprint w json-str)))

        (= method "POST")
        (do
          (let [body (io/ReadAll (.Body r))
                title (strings/TrimSpace body)]
            (add-note title)
            (.WriteHeader w 201)
            (fmt/Fprint w (str "Added: " title))))

        :else
        (http/Error w "Method not allowed" 405)))))

(.HandleFunc mux "/"
  (fn [w r]
    (fmt/Fprint w "LispGo Notes Server")))

;; --- MCP tools ---
(mcp/tool "list_notes" "List all notes"
  []
  (fn [params]
    (let [ns (list-notes)
          parts (map (fn [n] (str "\"" n "\"")) ns)]
      (str "[" (strings/Join (vec parts) ",") "]"))))

(mcp/tool "add_note" "Add a new note"
  [["title" "string" "Note title"]]
  (fn [params]
    (add-note (get params "title"))
    (str "Added: " (get params "title"))))

;; --- Start both ---
(go (fn []
  (http/ListenAndServe ":8080" mux)))

;; Give the HTTP server a moment to bind the port
(sleep 100)
(println "HTTP server on :8080")
(println "MCP server ready on stdio")
(mcp/serve "notes-app" "1.0.0")
