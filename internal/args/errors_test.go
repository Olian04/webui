package args

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Olian04/webui/internal/ir"
	"github.com/Olian04/webui/test/util/assert"
)

// Each way that an argument fails to be read or written is one of the named errors, so a caller can tell them apart by what they are and not by their words.
func TestAnArgumentThatFailsIsOfANamedKind(t *testing.T) {
	t.Parallel()

	okSpecs, _ := Spec(reflect.TypeFor[okArgs](), "/device/{id}")
	objects := objectCodec(t)

	for name, tc := range map[string]struct {
		err  error
		want error
	}{
		"a value of another type": {
			err:  encodeErr(NewCodec(reflect.TypeFor[okArgs](), okSpecs), objectArgs{}),
			want: ErrWrongType,
		},
		"a path argument that is empty": {
			err:  encodeErr(NewCodec(reflect.TypeFor[okArgs](), okSpecs), okArgs{}),
			want: ErrPathEmpty,
		},
		"a segment that is empty": {
			err:  encodeErr(objects, objectArgs{Bucket: "b", Key: []string{"a", "", "b"}}),
			want: ErrSegmentEmpty,
		},
		"a segment with a slash in it": {
			err:  encodeErr(objects, objectArgs{Bucket: "b", Key: []string{"a", "b/c"}}),
			want: ErrSegmentSlash,
		},
		"an element that holds the list separator": {
			err:  encodeErr(listCodec(t), listArgs{ID: "a", Tags: []string{"x" + ir.ListSep + "y"}}),
			want: ErrListSeparator,
		},
		"a rest value with an empty segment": {
			err:  decodeErr(objects, map[string]string{"bucket": "b", "key": "a//b"}),
			want: ErrSegmentsEmpty,
		},
		"a path value that the request lacks": {
			err:  parseErr(t),
			want: ErrPathRequired,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.True(t, tc.err != nil)
			assert.True(t, errors.Is(tc.err, tc.want))
		})
	}
}

// A spec for a field that the type lacks is a mistake of the library's own, and the panic is an error that says so.
func TestACodecForAFieldThatIsNotThereIsNamed(t *testing.T) {
	t.Parallel()

	defer func() {
		err, ok := recover().(error)
		assert.True(t, ok)
		assert.True(t, errors.Is(err, ErrNoField))
	}()
	NewCodec(reflect.TypeFor[okArgs](), []ir.ArgSpec{{Name: "x", Field: "Nothing"}})
}

func encodeErr(c *Codec, v any) error {
	_, _, err := c.Encode(v)
	return err
}

func decodeErr(c *Codec, raw map[string]string) error {
	_, err := c.Decode(raw)
	return err
}

func parseErr(t *testing.T) error {
	t.Helper()

	p := idParser()
	_, err := p.Parse(mustRequest(t, "/users/{id}/posts", "/users/123"))
	return err
}
