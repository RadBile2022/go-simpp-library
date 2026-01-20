package digisign

import (
	"log/slog"
	"math"
	"strconv"
)

type EMeteraiPosition int

const (
	EMeteraiPositionLeft EMeteraiPosition = iota
	EMeteraiPositionRight
)

const emeteraiGapX = 4

// GenEMeteraiOpts is the options for generating eMeterai coordinate.
type GenEMeteraiOpts struct {
	// Position is the position of the eMeterai.
	//
	// If not set, it will be set to the right as default.
	//
	// Default: EMeteraiPositionRight
	Position EMeteraiPosition
}

func strToInt(s string) int {
	i, err := strconv.ParseFloat(s, 64)
	if err != nil {
		slog.Error("Failed to convert string to int", slog.Any("error", err))
		return 0
	}
	return int(math.Ceil(i))
}

func intToStr(i int) string {
	return strconv.Itoa(i)
}

func getBoxWidth(coor *Coordinate) int {
	urx := strToInt(coor.URX)
	llx := strToInt(coor.LLX)
	return urx - llx
}

func createEMeteraiCoor(coor *Coordinate, opt *GenEMeteraiOpts) *Coordinate {
	oldLLX := strToInt(coor.LLX)
	oldLLY := strToInt(coor.LLY)
	oldURX := strToInt(coor.URX)
	oldURY := strToInt(coor.URY)

	boxWith := getBoxWidth(coor)

	var newLLX, newURX, newLLY, newURY int

	switch opt.Position {
	case EMeteraiPositionLeft:
		newLLX = oldLLX - boxWith - emeteraiGapX
		newLLY = oldLLY
		newURX = oldURX - boxWith - emeteraiGapX
		newURY = oldURY
	case EMeteraiPositionRight:
		newLLX = oldLLX + boxWith + emeteraiGapX
		newLLY = oldLLY
		newURX = oldURX + boxWith + emeteraiGapX
		newURY = oldURY
	default:
		slog.Error("Unknown eMeterai position")
		return nil
	}

	return &Coordinate{
		LLX:  intToStr(newLLX),
		LLY:  intToStr(newLLY),
		URX:  intToStr(newURX),
		URY:  intToStr(newURY),
		Page: coor.Page,
	}
}

// GenEMeteraiCoorForSigners generates eMeterai coordinate for signers.
//
// Each signer will have a different eMeterai coordinate. Default position is right.
//
// If you want to add eMeterai but only one for one document, please don't use this function.
//
// TODO: This function could be improved, for e.g: check document height and width, and adjust the coordinate accordingly.
func GenEMeteraiCoorForSigners(signers []*Signer, opts ...*GenEMeteraiOpts) []*Coordinate {
	slog.Debug("Generating eMeterai coordinate for signers...")

	if len(signers) == 0 {
		slog.Error("No signers found")
		return nil
	}

	var opt *GenEMeteraiOpts
	if len(opts) > 0 {
		opt = opts[0]
	}

	if opt == nil {
		opt = &GenEMeteraiOpts{
			Position: EMeteraiPositionRight,
		}
	}

	coors := make([]*Coordinate, len(signers))
	for idx, signer := range signers {
		coors[idx] = createEMeteraiCoor(signer.Coordinate, opt)
	}

	return coors
}
