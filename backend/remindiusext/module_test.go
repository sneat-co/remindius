package remindiusext

import (
	"testing"

	"github.com/sneat-co/remindius/backend/const4remindius"
	"github.com/sneat-co/sneat-go-core/extension"
)

func TestExtension(t *testing.T) {
	m := Extension()
	extension.AssertExtension(t, m, extension.Expected{
		ExtID:         const4remindius.ExtensionID,
		HandlersCount: 7,
		DelayersCount: 0,
	})
}
