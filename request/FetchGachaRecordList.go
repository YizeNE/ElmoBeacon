package request

import (
	"encoding/json"
	"github.com/pkg/errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type GachaResponseBody struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

var (
	// ErrUnauthorized 服务器以 HTTP 401/403 拒绝了请求（凭证无效）。
	ErrUnauthorized = errors.New("unauthorized")
	// ErrUnexpectedResponse 响应不是预期的 JSON 结构（可能是网关错误页或凭证失效后的拦截页）。
	ErrUnexpectedResponse = errors.New("unexpected response")
)

// APIError 是接口返回的业务错误（code != 0）。
type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return errors.Errorf("%s(Code:%d)", e.Message, e.Code).Error()
}

// IsTokenError 判断错误是否意味着“凭证可能已失效，需要重新抓包”。
func IsTokenError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrUnexpectedResponse) {
		return true
	}
	var apiErr *APIError
	return errors.As(err, &apiErr)
}

type GachaRecordListData struct {
	RecordList []struct {
		PoolId         int64 `json:"pool_id"`
		ItemId         int64 `json:"item"`
		GachaTimestamp int64 `json:"time"`
	} `json:"list"`
	Next string `json:"next"`
}

func FetchGachaRecordList(gachaUrl, accessToken, next string, poolType int64) (data GachaRecordListData, err error) {
	values := url.Values{}
	if next != "" {
		values.Set("next", next)
	}
	values.Set("type_id", strconv.FormatInt(poolType, 10))

	req, err := http.NewRequest("POST", gachaUrl, strings.NewReader(values.Encode()))
	if err != nil {
		return GachaRecordListData{}, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", accessToken)

	client, err := NewHttpClient()
	if err != nil {
		return GachaRecordListData{}, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return GachaRecordListData{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return GachaRecordListData{}, ErrUnauthorized
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return GachaRecordListData{}, err
	}

	var body GachaResponseBody
	err = json.Unmarshal(bodyBytes, &body)
	if err != nil {
		return GachaRecordListData{}, errors.Wrapf(ErrUnexpectedResponse, "failed to parse response body: %v", err)
	}

	if body.Code == 0 {
		err = json.Unmarshal(body.Data, &data)
		if err != nil {
			return GachaRecordListData{}, err
		}

		return data, nil
	} else {
		return GachaRecordListData{}, &APIError{Code: body.Code, Message: body.Message}
	}
}
