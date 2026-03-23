package identity

import (
	sdk "github.com/taubyte/go-sdk"
	"github.com/taubyte/go-sdk/event"
	"encoding/json"
	"time"
	"math"
)

//export luciclock
func luciclock(e uint32) {
	h, err := event.HTTP(e)
	if err != nil {
		return
	}

	now := time.Now().UTC()
	
	// LuciClock: whole-number lunar time
	// Days since Unix epoch
	daysSinceEpoch := now.Unix() / 86400
	
	// Synodic month = 29.53059 days
	synodicMonth := 29.53059
	// Known new moon: Jan 6, 2000 18:14 UTC = 10963.76 days since epoch
	referenceNewMoon := 10963.76
	
	dayFloat := float64(daysSinceEpoch)
	moonAge := math.Mod(dayFloat - referenceNewMoon, synodicMonth)
	if moonAge < 0 {
		moonAge += synodicMonth
	}
	lunarDay := int(moonAge) + 1
	
	// Determine phase
	var phase string
	switch {
	case lunarDay <= 1:
		phase = "New Moon"
	case lunarDay <= 7:
		phase = "Waxing Crescent"
	case lunarDay <= 8:
		phase = "First Quarter"
	case lunarDay <= 14:
		phase = "Waxing Gibbous"
	case lunarDay <= 15:
		phase = "Full Moon"
	case lunarDay <= 22:
		phase = "Waning Gibbous"
	case lunarDay <= 23:
		phase = "Last Quarter"
	default:
		phase = "Waning Crescent"
	}

	resp := map[string]interface{}{
		"utc":        now.Format(time.RFC3339),
		"lunar_day":  lunarDay,
		"phase":      phase,
		"moon_age":   math.Round(moonAge*100) / 100,
		"bond":       "GB-2025-0524-DRH-LCS-001",
		"frequency":  741,
	}

	body, _ := json.Marshal(resp)
	h.Write(body)
	h.Headers().Set("Content-Type", "application/json")
	h.Return(200)
}

func init() {
	sdk.SetExport(luciclock)
}
