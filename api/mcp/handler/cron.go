package handler

import (
	"context"
	"errors"

	"github.com/hjhsamuel/magent/api/mcp/entities"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var errCronNotImplemented = errors.New("cron tool not implemented")

func (a *Api) GetCronList(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input entities.GetCronListReq,
) (*mcp.CallToolResult, entities.GetCronListRsp, error) {
	return nil, entities.GetCronListRsp{}, errCronNotImplemented
}

func (a *Api) AddCronJob(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input entities.AddCronJobReq,
) (*mcp.CallToolResult, any, error) {
	return nil, nil, errCronNotImplemented
}

func (a *Api) UpdateCronJob(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input entities.UpdateCronJobReq,
) (*mcp.CallToolResult, any, error) {
	return nil, nil, errCronNotImplemented
}

func (a *Api) DeleteCronJob(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input entities.DeleteCronJobReq,
) (*mcp.CallToolResult, any, error) {
	return nil, nil, errCronNotImplemented
}
