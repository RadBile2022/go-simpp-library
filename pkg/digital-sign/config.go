package digitalsign

import (
	"github.com/dev-digitalproject/go-simpp-library/enum"
	"github.com/dev-digitalproject/go-simpp-library/pkg/digital-sign/digisign"
)

type EMeteraiConfig struct {
	Enable   bool
	Position digisign.EMeteraiPosition
}

var EMeteraiConfigMap map[enum.DocumentTypeCode]EMeteraiConfig = map[enum.DocumentTypeCode]EMeteraiConfig{
	enum.DocumentTypeCodeBAKesepakatanClaim: {
		Enable:   true,
		Position: digisign.EMeteraiPositionRight,
	},
}
