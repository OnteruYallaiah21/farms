package reports

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type analyticsQuery struct {
	MonthsBack int
	From       time.Time
	To         time.Time
	Custom     bool
}

func parseAnalyticsQuery(r *http.Request) (analyticsQuery, error) {
	fromRaw := strings.TrimSpace(r.URL.Query().Get("from"))
	toRaw := strings.TrimSpace(r.URL.Query().Get("to"))
	if fromRaw != "" || toRaw != "" {
		if fromRaw == "" || toRaw == "" {
			return analyticsQuery{}, fmt.Errorf("from and to are required together")
		}
		from, err := time.Parse("2006-01-02", fromRaw)
		if err != nil {
			return analyticsQuery{}, fmt.Errorf("from must be YYYY-MM-DD")
		}
		to, err := time.Parse("2006-01-02", toRaw)
		if err != nil {
			return analyticsQuery{}, fmt.Errorf("to must be YYYY-MM-DD")
		}
		return analyticsQuery{From: from, To: to, Custom: true}, nil
	}

	months := 6
	if raw := strings.TrimSpace(r.URL.Query().Get("months")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return analyticsQuery{}, fmt.Errorf("months must be an integer")
		}
		months = parsed
	}
	return analyticsQuery{MonthsBack: months, Custom: false}, nil
}
