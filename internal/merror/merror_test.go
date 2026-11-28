package merror_test

import (
	"testing"

	"github.com/vanclief/maroto/v2/internal/merror"

	"github.com/stretchr/testify/assert"
	"github.com/vanclief/maroto/v2/pkg/consts/fontfamily"
	"github.com/vanclief/maroto/v2/pkg/consts/fontstyle"
)

func TestDefaultErrorText(t *testing.T) {
	t.Parallel()
	// Assert
	assert.Equal(t, fontfamily.Arial, merror.DefaultErrorText.Family)
	assert.Equal(t, fontstyle.Bold, merror.DefaultErrorText.Style)
	assert.Equal(t, 10.0, merror.DefaultErrorText.Size)
	assert.Equal(t, 255, merror.DefaultErrorText.Color.Red)
	assert.Equal(t, 0, merror.DefaultErrorText.Color.Green)
	assert.Equal(t, 0, merror.DefaultErrorText.Color.Blue)
}
