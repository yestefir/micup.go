package model

import "testing"

func TestEmbedConvenienceMethods(t *testing.T) {
	base := NewEmbed().AddField("one", "1")
	got := base.AddInlineField("two", "2").WithAuthorName("author").WithFooterText("footer")
	if len(base.Fields) != 1 || len(got.Fields) != 2 || base.Fields[0].Inline || !got.Fields[1].Inline {
		t.Fatal("fields or value semantics changed")
	}
	if got.Author.Name != "author" || got.Footer.Text != "footer" {
		t.Fatal("author or footer missing")
	}
	if err := got.Validate(); err != nil {
		t.Fatal(err)
	}
}
