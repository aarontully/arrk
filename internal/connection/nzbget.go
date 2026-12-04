package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

type NZBGetClient struct {
	api      *serviceAPI
	username string
	password string
}

type nzbGetRPCRequest struct {
	Method string `json:"method"`
	Params []any  `json:"params"`
	ID     int    `json:"id"`
}

type nzbGetRPCResponse struct {
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

func NewNZBGetClient(baseURL, username, password string) (*NZBGetClient, error) {
	api, err := newServiceAPI(baseURL, "", "", "")
	if err != nil {
		return nil, err
	}
	return &NZBGetClient{api: api, username: username, password: password}, nil
}

func (c *NZBGetClient) Version(ctx context.Context) (string, error) {
	var version string
	if err := c.call(ctx, "version", &version); err != nil {
		return "", err
	}
	return version, nil
}

func (c *NZBGetClient) Status(ctx context.Context) (map[string]any, error) {
	var status map[string]any
	if err := c.call(ctx, "status", &status); err != nil {
		return nil, err
	}
	return status, nil
}

func (c *NZBGetClient) Call(ctx context.Context, method string, params []any, result any) error {
	return c.callParams(ctx, method, params, result)
}

func (c *NZBGetClient) call(ctx context.Context, method string, result any) error {
	return c.callParams(ctx, method, []any{}, result)
}

func (c *NZBGetClient) callParams(ctx context.Context, method string, params []any, result any) error {
	payload, err := json.Marshal(nzbGetRPCRequest{Method: method, Params: params, ID: 1})
	if err != nil {
		return err
	}
	var response nzbGetRPCResponse
	if err := c.api.request(ctx, "POST", "/jsonrpc", bytes.NewReader(payload), &response, c.username, c.password); err != nil {
		return fmt.Errorf("NZBGet %s check failed: %w", method, err)
	}
	if len(response.Error) > 0 && string(response.Error) != "null" {
		return fmt.Errorf("NZBGet %s returned an RPC error: %s", method, response.Error)
	}
	if len(response.Result) == 0 || string(response.Result) == "null" {
		return fmt.Errorf("NZBGet %s returned no result", method)
	}
	if err := json.Unmarshal(response.Result, result); err != nil {
		return fmt.Errorf("could not read NZBGet %s result: %w", method, err)
	}
	return nil
}
