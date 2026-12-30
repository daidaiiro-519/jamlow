// Command rules puts the rules into a web page: WebAssembly with one function,
// jamlowRules(json) -> json.
package main

import (
	"syscall/js"

	"github.com/daidaiiro-519/jamlow/internal/rules"
)

func main() {
	js.Global().Set("jamlowRules", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return `{"error":"one JSON text is needed"}`
		}
		out, err := rules.Call([]byte(args[0].String()))
		if err != nil {
			return `{"error":"the data could not be read"}`
		}
		return string(out)
	}))
	select {}
}
