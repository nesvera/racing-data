package device

import (
	"errors"
)

var ErrDeviceExternalIdAlreadyExists = errors.New("device external ID already exist")
var ErrDeviceNoRow = errors.New("no row found")
