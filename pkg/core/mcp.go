package core

import (
	"fmt"
	"os"

	"lispgo/pkg/mcp"
	"lispgo/pkg/types"
)

// MCP registration accumulators — stored until mcp/serve is called.
var (
	mcpTools     []mcpToolDef
	mcpResources []mcpResourceDef
	mcpPrompts   []mcpPromptDef
)

type mcpToolDef struct {
	info    mcp.ToolInfo
	handler types.Value // Lisp function
}

type mcpResourceDef struct {
	info    mcp.ResourceInfo
	handler types.Value // Lisp function
}

type mcpPromptDef struct {
	info    mcp.PromptInfo
	handler types.Value // Lisp function
}

// LoadMCP registers mcp/tool, mcp/resource, mcp/prompt, mcp/serve.
func LoadMCP(e interface{}) {
	type envSetter interface {
		Set(string, types.Value)
	}
	env := e.(envSetter)

	env.Set("mcp/tool", &types.Func{Name: "mcp/tool", Fn: fnMcpTool})
	env.Set("mcp/resource", &types.Func{Name: "mcp/resource", Fn: fnMcpResource})
	env.Set("mcp/prompt", &types.Func{Name: "mcp/prompt", Fn: fnMcpPrompt})
	env.Set("mcp/serve", &types.Func{Name: "mcp/serve", Fn: fnMcpServe})
}

// (mcp/tool "name" "description" [["param" "type" "desc"] ...] handler-fn)
func fnMcpTool(args []types.Value) (types.Value, error) {
	if len(args) != 4 {
		return nil, fmt.Errorf("mcp/tool requires 4 arguments: name, description, params, handler")
	}

	name, ok := args[0].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/tool: name must be a string")
	}
	desc, ok := args[1].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/tool: description must be a string")
	}

	paramVec, ok := args[2].(*types.Vector)
	if !ok {
		return nil, fmt.Errorf("mcp/tool: params must be a vector")
	}

	schema := mcp.InputSchema{
		Type:       "object",
		Properties: make(map[string]mcp.PropertySchema),
	}

	for _, item := range paramVec.Items {
		pv, ok := item.(*types.Vector)
		if !ok {
			return nil, fmt.Errorf("mcp/tool: each param must be a vector [name type desc]")
		}
		if len(pv.Items) != 3 {
			return nil, fmt.Errorf("mcp/tool: each param must have 3 elements [name type desc]")
		}
		pName, ok := pv.Items[0].(types.String)
		if !ok {
			return nil, fmt.Errorf("mcp/tool: param name must be a string")
		}
		pType, ok := pv.Items[1].(types.String)
		if !ok {
			return nil, fmt.Errorf("mcp/tool: param type must be a string")
		}
		pDesc, ok := pv.Items[2].(types.String)
		if !ok {
			return nil, fmt.Errorf("mcp/tool: param description must be a string")
		}
		schema.Properties[pName.Val] = mcp.PropertySchema{
			Type:        pType.Val,
			Description: pDesc.Val,
		}
		schema.Required = append(schema.Required, pName.Val)
	}

	info := mcp.ToolInfo{
		Name:        name.Val,
		Description: desc.Val,
		InputSchema: schema,
	}

	mcpTools = append(mcpTools, mcpToolDef{info: info, handler: args[3]})
	return types.NIL, nil
}

// (mcp/resource "uri" "name" "mime-type" handler-fn)
func fnMcpResource(args []types.Value) (types.Value, error) {
	if len(args) != 4 {
		return nil, fmt.Errorf("mcp/resource requires 4 arguments: uri, name, mime-type, handler")
	}

	uri, ok := args[0].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/resource: uri must be a string")
	}
	name, ok := args[1].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/resource: name must be a string")
	}
	mime, ok := args[2].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/resource: mime-type must be a string")
	}

	info := mcp.ResourceInfo{
		URI:      uri.Val,
		Name:     name.Val,
		MimeType: mime.Val,
	}

	mcpResources = append(mcpResources, mcpResourceDef{info: info, handler: args[3]})
	return types.NIL, nil
}

// (mcp/prompt "name" "description" [["arg" "desc"] ...] handler-fn)
func fnMcpPrompt(args []types.Value) (types.Value, error) {
	if len(args) != 4 {
		return nil, fmt.Errorf("mcp/prompt requires 4 arguments: name, description, args, handler")
	}

	name, ok := args[0].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/prompt: name must be a string")
	}
	desc, ok := args[1].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/prompt: description must be a string")
	}

	argVec, ok := args[2].(*types.Vector)
	if !ok {
		return nil, fmt.Errorf("mcp/prompt: arguments must be a vector")
	}

	var promptArgs []mcp.PromptArgument
	for _, item := range argVec.Items {
		av, ok := item.(*types.Vector)
		if !ok {
			return nil, fmt.Errorf("mcp/prompt: each argument must be a vector [name desc]")
		}
		if len(av.Items) < 2 {
			return nil, fmt.Errorf("mcp/prompt: each argument must have at least 2 elements [name desc]")
		}
		aName, ok := av.Items[0].(types.String)
		if !ok {
			return nil, fmt.Errorf("mcp/prompt: argument name must be a string")
		}
		aDesc, ok := av.Items[1].(types.String)
		if !ok {
			return nil, fmt.Errorf("mcp/prompt: argument description must be a string")
		}
		promptArgs = append(promptArgs, mcp.PromptArgument{
			Name:        aName.Val,
			Description: aDesc.Val,
			Required:    true,
		})
	}

	info := mcp.PromptInfo{
		Name:        name.Val,
		Description: desc.Val,
		Arguments:   promptArgs,
	}

	mcpPrompts = append(mcpPrompts, mcpPromptDef{info: info, handler: args[3]})
	return types.NIL, nil
}

// (mcp/serve "server-name" "version")
func fnMcpServe(args []types.Value) (types.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("mcp/serve requires 2 arguments: name, version")
	}

	name, ok := args[0].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/serve: name must be a string")
	}
	version, ok := args[1].(types.String)
	if !ok {
		return nil, fmt.Errorf("mcp/serve: version must be a string")
	}

	server := mcp.NewServer(name.Val, version.Val)

	// Register tools
	for _, t := range mcpTools {
		handler := t.handler
		server.RegisterTool(t.info, func(arguments map[string]any) (result string, err error) {
			defer func() {
				if r := recover(); r != nil {
					if lispErr, ok := r.(*types.LispError); ok {
						err = fmt.Errorf("%s", lispErr.Message)
					} else {
						err = fmt.Errorf("%v", r)
					}
				}
			}()
			lispArgs := jsonToLisp(arguments)
			val, callErr := callFn(handler, []types.Value{lispArgs})
			if callErr != nil {
				return "", callErr
			}
			return lispValueToString(val), nil
		})
	}

	// Register resources
	for _, r := range mcpResources {
		handler := r.handler
		server.RegisterResource(r.info, func(uri string) (result string, err error) {
			defer func() {
				if r := recover(); r != nil {
					if lispErr, ok := r.(*types.LispError); ok {
						err = fmt.Errorf("%s", lispErr.Message)
					} else {
						err = fmt.Errorf("%v", r)
					}
				}
			}()
			val, callErr := callFn(handler, []types.Value{types.String{Val: uri}})
			if callErr != nil {
				return "", callErr
			}
			return lispValueToString(val), nil
		})
	}

	// Register prompts
	for _, p := range mcpPrompts {
		handler := p.handler
		server.RegisterPrompt(p.info, func(arguments map[string]any) (msgs []mcp.PromptMessage, err error) {
			defer func() {
				if r := recover(); r != nil {
					if lispErr, ok := r.(*types.LispError); ok {
						err = fmt.Errorf("%s", lispErr.Message)
					} else {
						err = fmt.Errorf("%v", r)
					}
				}
			}()
			lispArgs := jsonToLisp(arguments)
			val, callErr := callFn(handler, []types.Value{lispArgs})
			if callErr != nil {
				return nil, callErr
			}
			return lispToPromptMessages(val)
		})
	}

	// Redirect println/prn to stderr so they don't corrupt the JSON-RPC stream
	PrintWriter = os.Stderr

	// Serve on stdin/stdout (blocks)
	err := server.Serve(os.Stdin, os.Stdout)
	if err != nil {
		return nil, fmt.Errorf("mcp/serve: %v", err)
	}
	return types.NIL, nil
}

// jsonToLisp converts a JSON-decoded Go value to a Lisp value.
func jsonToLisp(v any) types.Value {
	if v == nil {
		return types.NIL
	}
	switch val := v.(type) {
	case map[string]any:
		m := types.NewHashMap()
		for k, v := range val {
			m = m.Set(types.String{Val: k}, jsonToLisp(v))
		}
		return m
	case []any:
		items := make([]types.Value, len(val))
		for i, item := range val {
			items[i] = jsonToLisp(item)
		}
		return types.NewVector(items...)
	case string:
		return types.String{Val: val}
	case float64:
		// JSON numbers are float64; if it's a whole number, use Int
		if val == float64(int64(val)) {
			return types.Int{Val: int64(val)}
		}
		return types.Float{Val: val}
	case bool:
		if val {
			return types.TRUE
		}
		return types.FALSE
	default:
		return types.String{Val: fmt.Sprintf("%v", val)}
	}
}

// lispValueToString extracts the string content from a Lisp value.
func lispValueToString(v types.Value) string {
	if s, ok := v.(types.String); ok {
		return s.Val
	}
	return v.String()
}

// lispToPromptMessages converts a Lisp vector/list of hashmaps to PromptMessages.
func lispToPromptMessages(v types.Value) ([]mcp.PromptMessage, error) {
	var items []types.Value
	switch seq := v.(type) {
	case *types.List:
		items = seq.Items
	case *types.Vector:
		items = seq.Items
	default:
		return nil, fmt.Errorf("prompt handler must return a sequence of messages")
	}

	var messages []mcp.PromptMessage
	for _, item := range items {
		m, ok := item.(*types.HashMap)
		if !ok {
			return nil, fmt.Errorf("each prompt message must be a map")
		}
		roleVal := m.Get(types.Keyword{Name: "role"})
		contentVal := m.Get(types.Keyword{Name: "content"})

		role := lispValueToString(roleVal)
		content := lispValueToString(contentVal)

		messages = append(messages, mcp.PromptMessage{
			Role:    role,
			Content: mcp.PromptContent{Type: "text", Text: content},
		})
	}
	return messages, nil
}
