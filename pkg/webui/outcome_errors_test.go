package webui

import (
	"context"
	"errors"
	"image"
	"testing"

	"github.com/Olian04/webui/test/util/assert"
)

type outcomeModel struct{ N string }

// An Outcome that is wrong in a way that the author of the Run can fix has a name, and the cause of a redirect that failed is in the chain.
func TestAnOutcomeThatIsWrongIsNamed(t *testing.T) {
	t.Parallel()

	_, err := lowerOutcome[outcomeModel](Success("x").Back().Stay())
	assert.True(t, errors.Is(err, ErrOutcomeWhere))

	_, err = lowerOutcome[outcomeModel](Success("x").Then(Target{url: "/a"}).Back())
	assert.True(t, errors.Is(err, ErrOutcomeWhere))

	_, err = lowerOutcome[outcomeModel](Reject(Field[int](Int[int]{Label: "n"}, "bad")))
	assert.True(t, errors.Is(err, ErrRejectModel))

	// A redirect whose Open failed: what failed is in the chain.
	_, err = lowerOutcome[outcomeModel](Success("x").Then(Open(context.Background(), PageID[NoArgs]("/p"), NoArgs{})))
	assert.True(t, errors.Is(err, ErrNoApp))
}

// A logo that cannot be encoded is refused by name, with what the encoder said in the chain.
func TestALogoThatCannotBeEncodedIsNamed(t *testing.T) {
	t.Parallel()

	_, err := lowerBrand(Brand{Name: "x", Logo: image.NewRGBA(image.Rect(0, 0, 0, 0))})
	assert.True(t, errors.Is(err, ErrLogoEncode))
}
