package timestamp

import (
	"encoding/json"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"
)

type Timestamp time.Time

func FromTime(value time.Time) Timestamp {
	return Timestamp(value)
}

func (t Timestamp) Time() time.Time {
	return time.Time(t)
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.Time().UnixMilli())
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	var milliseconds int64
	if err := json.Unmarshal(data, &milliseconds); err != nil {
		return err
	}

	*t = Timestamp(time.UnixMilli(milliseconds).UTC())

	return nil
}

func TimestampToAPITimestamp(
	ts *timestamppb.Timestamp,
) *Timestamp {

	if ts == nil {
		return nil
	}

	t := FromTime(ts.AsTime())

	return &t
}
