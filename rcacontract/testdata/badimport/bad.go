// Package bad imports a module path, so the import gate must refuse it.
package bad

import _ "example.invalid/notstdlib"
