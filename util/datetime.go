package util

import "time"

func GetDateTimeNow_KST() string {
	// KST (Korea Standard Time) is UTC+9
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return ""
	}
	now := time.Now().In(loc)
	return now.Format(time.RFC3339)
}

// GetDateTime을 iso string으로 리턴한다.
func GetDateTimeNow_utc() string {
	now := time.Now().UTC()
	return now.Format(time.RFC3339)
}

// GetKSTDate(utc_date_time string)
// utc 기준의 iso 스트링에서 KST 기준으로의 날짜 YYYYMMDD 만 리턴한다.
func GetKSTDate(utc_date_time string) string {
	// KST (Korea Standard Time) is UTC+9
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return ""
	}
	t, err := time.Parse(time.RFC3339, utc_date_time)
	if err != nil {
		return ""
	}
	kst_date := t.In(loc).Format("2006-01-02")
	return kst_date
}

func ConvertKSTYmdHmsToUTC_RFC3339(input string) string {
	// 1) KST 로케이션
	loc, _ := time.LoadLocation("Asia/Seoul")
	// 2) 입력 포맷 지정
	layout := "20060102150405" // yyyyMMddHHmmss

	// 3) KST 기준으로 파싱
	t, _ := time.ParseInLocation(layout, input, loc)

	// 4) UTC 로 변환 + RFC3339 포맷
	return t.UTC().Format(time.RFC3339)
}
