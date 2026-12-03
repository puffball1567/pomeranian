package tree

type Document struct {
	Root *Section
}

type Section struct {
	Owner *Document
	First *Paragraph
}

type Paragraph struct {
	Section *Section
	Value   int32
}

func NewDocument() *Document {
	return new(Document)
}

func Attach(document *Document, section *Section) {
	document.Root = section
	section.Owner = document
}

func OwnerOf(section *Section) *Document {
	return section.Owner
}

func (document *Document) Count() int32 {
	if document.Root == nil {
		return int32(0)
	}
	return int32(1)
}

func Result() int32 {
	document := NewDocument()
	section := new(Section)
	paragraph := new(Paragraph)
	paragraph.Value = int32(1)
	section.First = paragraph
	paragraph.Section = section
	Attach(document, section)
	if OwnerOf(document.Root) != document {
		return int32(0)
	}
	result := document.Count()
	document.Root = nil
	paragraph.Section = nil
	return result
}
