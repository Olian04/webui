package ir

import (
	"context"
	"io"
)

// FileKind is a kind of file that a field accepts, as the library tells it by what the file holds and not by what it is called.
type FileKind string

// The kinds. FileImage is the four images together, and FileAny is any file.
const (
	FilePNG   FileKind = "png"
	FileJPEG  FileKind = "jpeg"
	FileGIF   FileKind = "gif"
	FileWebP  FileKind = "webp"
	FileImage FileKind = "image"
	FilePDF   FileKind = "pdf"
	FileJSON  FileKind = "json"
	FileCSV   FileKind = "csv"
	FileText  FileKind = "text"
	FileAny   FileKind = "any"
)

// Order is where the kind comes among the kinds that a file is matched against: the more exactly a kind says what a file is, the
// sooner it is tried, so that a file which is several kinds is the most specific of those that a field takes, whatever order the
// field lists them in. The images and the PDF are told apart by their first bytes and exclude one another; JSON, a grammar that a
// CSV or a text is not, is before CSV, which is before text, which any file is; and FileAny is last. FileImage is four of the
// kinds before it, and has the place of the first of them.
func (k FileKind) Order() int {
	switch k {
	case FilePNG, FileImage:
		return 0
	case FileJPEG:
		return 1
	case FileGIF:
		return 2
	case FileWebP:
		return 3
	case FilePDF:
		return 4
	case FileJSON:
		return 10
	case FileCSV:
		return 11
	case FileText:
		return 20
	case FileAny:
		return 30
	}
	return 40 // a kind that is not known is tried last
}

// FileSpec is what makes a Field a file input: what it accepts, how large, what is stored, and how a new file is stored.
type FileSpec struct {
	// Kinds are the kinds accepted. Empty, and FileAny, mean any file.
	Kinds []FileKind

	// Max is the most bytes a file may have.
	Max int64

	// Removable says a visitor may remove the file that is stored, without choosing another.
	Removable bool

	// Stored is the file that the model has, or nil for none.
	Stored func(model any) *StoredFile

	// Store hands a file to the model: a new upload, or nil for a file that is removed. It is nil for a field that is only read.
	Store func(model any, up *Upload)
}

// MayBeImage is whether a field could hold a picture: it takes any file, or a kind that is an image.
func (s *FileSpec) MayBeImage() bool {
	if len(s.Kinds) == 0 {
		return true
	}
	for _, k := range s.Kinds {
		switch k {
		case FilePNG, FileJPEG, FileGIF, FileWebP, FileImage, FileAny:
			return true
		}
	}
	return false
}

// StoredFile is a file that the app holds: what the page says of it.
type StoredFile struct {
	Name string
	Size int64
	URL  string // where the app serves it, "" for no link

	// Open reads the file, which the library does to make a small picture of an image; nil for a file that cannot be read, which has none.
	Open func(ctx context.Context) (io.ReadCloser, error)

	// Version tells the file from every other that the field has held: it changes whenever the file does. The picture is kept under it, so a
	// Version that two files share shows one of them as the other. "" for none, and a file with no Version has no picture.
	Version string
}

// Upload is a file that a visitor sent to a file field, which is held in memory until the request is answered.
type Upload struct {
	Name         string   // the base name that the visitor's browser gave it, made safe
	RawName      string   // the name exactly as the browser sent it
	ContentType  string   // what the file holds, as the library found it, and not what the browser said
	DeclaredType string   // the media type that the browser said, "" when it said none
	Kind         FileKind // which of the kinds that have a name it was found to be; FileAny for none of them
	Data         []byte   // the whole of the file
}

// Files are what a submission carried besides its values.
type Files struct {
	// Uploads are the file that each file field was given, by the field's name. A field that was given none is not in it.
	Uploads map[string]*Upload

	// Refused are the words for each file that was refused as it arrived, by the field's name: it was too large, or not a kind that the
	// field takes. Such a file has no upload.
	Refused map[string]string

	// Removed are the file fields whose stored file the visitor asked to remove, by name.
	Removed map[string]bool
}
