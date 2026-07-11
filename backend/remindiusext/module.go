package remindiusext

import (
	"github.com/sneat-co/remindius/backend/api4remindius"
	"github.com/sneat-co/remindius/backend/const4remindius"
	"github.com/sneat-co/sneat-go-core/extension"
)

// Extension returns the Remindius extension config for registration in sneat-go.
func Extension() extension.Config {
	return extension.NewExtension(const4remindius.ExtensionID,
		extension.RegisterRoutes(api4remindius.RegisterHttpRoutes),
	)
}
