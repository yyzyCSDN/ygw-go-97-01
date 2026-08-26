package record

import (
	"strconv"

	"coalconveyor/internal/model"

	"github.com/cespare/xxhash/v2"
)

func fingerprint(rec model.RunRecord) uint64 {
	return xxhash.Sum64String(rec.BeltID + "|" + rec.Action + "|" + rec.Detail + "|" + strconv.FormatInt(rec.Seq, 10))
}
