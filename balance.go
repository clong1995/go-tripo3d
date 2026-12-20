package tripo3d

import (
	"encoding/json/v2"
	"io"
	"net/http"

	"github.com/pkg/errors"
)

func Balance(apiKey string) (float64, error) {
	var ak = ""

	if apiKey != "" {
		ak = apiKey
	} else if tripo3DApiKey != "" {
		ak = tripo3DApiKey
	}

	if ak == "" {
		return 0, errors.New("apiKey is empty")
	}

	req, err := http.NewRequest(http.MethodGet, baseURL+"/account/balance", nil)
	if err != nil {
		return 0, errors.WithStack(err)
	}
	req.Header.Set("Authorization", "Bearer "+ak)

	resp, err := client.Do(req)
	if err != nil {
		return 0, errors.WithStack(err)
	}
	defer func() {
		resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, errors.Errorf("code=%d body=%s", resp.StatusCode, body)
	}

	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Balance       float64 `json:"balance"`
			Frozen        float64 `json:"frozen"`
			Currency      string  `json:"currency"`
			BalanceAmount string  `json:"balance_amount"`
			FrozenAmount  string  `json:"frozen_amount"`
		} `json:"data"`
	}

	if err = json.UnmarshalRead(resp.Body, &res); err != nil {
		return 0, errors.WithStack(err)
	}

	if res.Code != 0 {
		return 0, errors.Errorf("tripo: code=%d message=%s", res.Code, res.Message)
	}

	return res.Data.Balance, nil
}
