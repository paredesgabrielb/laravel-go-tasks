package resources

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:views
var files embed.FS

var Views fs.FS

func init() {
	sub, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}

	Views = sub

	content, err := fs.ReadFile(Views, "tasks/index.html")
	fmt.Println("HTML CONTENT:", len(content), "ERROR:", err)
}
