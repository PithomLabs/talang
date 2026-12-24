package talang

import (
	"github.com/PithomLabs/talang/corefn/cmp"
	"github.com/PithomLabs/talang/corefn/list"
	"github.com/PithomLabs/talang/corefn/mapping"
	"github.com/PithomLabs/talang/corefn/math"
	"github.com/PithomLabs/talang/corefn/misc"
	"github.com/PithomLabs/talang/corefn/string"
	"github.com/PithomLabs/talang/corefn/time"
	"github.com/PithomLabs/talang/interpreter"
)

// registerCoreFunctions installs the full legacy function library on one
// interpreter instance. Registration is explicit per instance: importing
// these packages registers nothing anywhere.
func registerCoreFunctions(interp *interpreter.Interpreter) error {
	for _, set := range [][]interpreter.TaFunction{
		cmp.AllOperations(),
		list.AllOperations(),
		mapping.AllOperations(),
		math.AllOperations(),
		misc.AllOperations(),
		string.AllOperations(),
		time.AllOperations(),
	} {
		if err := interp.RegisterFunction(set...); err != nil {
			return err
		}
	}
	return nil
}
