package variable

import "time"

type Data struct {
	TrxNo     int
	TrxDate   time.Time
	TrxDetail string
	Amount    int
}
