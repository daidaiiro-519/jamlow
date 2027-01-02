package transport

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/daidaiiro-519/jamlow/internal/tools"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// add registers a tool with what tools.json says about it, and about the
// collections it reads.
func add[In, Out any](s *mcp.Server, t *mcp.Tool, h mcp.ToolHandlerFor[In, Out]) {
	is := tools.Of(t.Name)
	t.Description = is.Description()
	form, err := jsonschema.For[In](nil)
	if err != nil {
		panic(err)
	}
	if f := form.Properties["files"]; f != nil && f.Items != nil && is.Kinds() != "" {
		f.Items.Properties["collection"].Description = is.Kinds()
	}
	t.InputSchema = form
	mcp.AddTool(s, t, h)
}

// refused is the answer to an operation that was not done: a failure, with
// everything the answer holds.
func refused(r any) (*mcp.CallToolResult, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{IsError: true, StructuredContent: json.RawMessage(b), Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil
}

var lacking = regexp.MustCompile(`missing properties: \[([^\]]*)\]`)

// hinted adds to every failure what to do next. The form of the arguments is
// checked before a tool is asked, so that it can't be added there.
func hinted(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		r, err := next(ctx, method, req)
		failed, is := r.(*mcp.CallToolResult)
		call, asked := req.(*mcp.CallToolRequest)
		if err != nil || !is || !asked || failed == nil || !failed.IsError || failed.StructuredContent != nil || len(failed.Content) != 1 {
			return r, err
		}
		said, is := failed.Content[0].(*mcp.TextContent)
		if !is {
			return r, err
		}
		t := tools.Of(call.Params.Name)
		if m := lacking.FindStringSubmatch(said.Text); m != nil {
			said.Text = "必要な値がありません：" + strings.NewReplacer(`"`, "", ", ", "、", ",", "、").Replace(m[1])
		}
		said.Text += "\n次の操作：" + t.Next + "\n例：" + t.Example
		return r, err
	}
}
