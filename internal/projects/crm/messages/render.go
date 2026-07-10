package messages

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/sofia-ctx/sofia/pkg/toon"
)

func renderTOON(w io.Writer, msgs []Message) {
	fmt.Fprintf(w, "messages[%d]{kind,message,handler,result}:\n", len(msgs))
	for _, m := range msgs {
		fmt.Fprintf(w, "%s%s,%s,%s,%s\n", toon.Indent,
			m.Kind, toon.Scalar(m.Message), toon.Scalar(m.Handler), toon.Scalar(m.Result))
	}
}

func renderMarkdown(w io.Writer, msgs []Message) {
	fmt.Fprintf(w, "# Messages (%d)\n\n", len(msgs))
	fmt.Fprintln(w, "| Kind | Message | Handler | Result |")
	fmt.Fprintln(w, "| --- | --- | --- | --- |")
	for _, m := range msgs {
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", m.Kind, m.Message, m.Handler, m.Result)
	}
}

func renderJSON(w io.Writer, msgs []Message) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(msgs)
}
