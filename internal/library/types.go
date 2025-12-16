package library

import (
	"encoding/json"
)

type SeatResponse struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data SeatData `json:"data"`
}

type SeatDetail struct {
	IsAvailable  bool   `json:"isAvailable"`
	Code         string `json:"code"`
	IsEgress     bool   `json:"isEgress"`
	ID           int    `json:"id"`
	IsActive     bool   `json:"isActive"`
	SeatTypeName string `json:"seatTypeName"`
}

type SeatData struct {
	ActiveSeatCount int
	SeatDetails     map[string]SeatDetail
}

func (sd *SeatData) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	sd.SeatDetails = make(map[string]SeatDetail)

	for key, rawValue := range raw {
		if key == "activeSeatCount" {
			if err := json.Unmarshal(rawValue, &sd.ActiveSeatCount); err != nil {
				return err
			}
		} else {
			var detail SeatDetail
			if err := json.Unmarshal(rawValue, &detail); err != nil {
				continue
			}
			sd.SeatDetails[key] = detail
		}
	}

	return nil
}