package outuput

import (
	"fmt"

	"github.com/fatih/color"
)

func PrintError(value any) {
	fmt.Println(value)

	switch t := value.(type) {
	case string:
		color.Red(t)
	case int:
		color.Red("Error code %d", t)
	default:
		color.Red("Unkown error")
	}
}
