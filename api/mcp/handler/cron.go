package handler

import (
	"context"
	"errors"

	"github.com/hjhsamuel/magent/api/mcp/mcpentities"
	"github.com/hjhsamuel/magent/api/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (a *Api) GetCronList(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input mcpentities.GetCronListReq,
) (*mcp.CallToolResult, mcpentities.GetCronListRsp, error) {
	auth, err := utils.GetMcpAuth(ctx)
	if err != nil {
		return nil, mcpentities.GetCronListRsp{}, err
	}

	if input.Limit < 1 || input.Limit > 50 {
		return nil, mcpentities.GetCronListRsp{}, errors.New("limit must be from 1 to 50")
	}

	objs, err := a.srv.GetCronList(auth, input.Offset, input.Limit, input.Status)
	if err != nil {
		return nil, mcpentities.GetCronListRsp{}, err
	}

	rsp := mcpentities.GetCronListRsp{
		Offset: input.Offset,
		Data:   make([]*mcpentities.CronInfo, 0, len(objs)),
	}
	for _, item := range objs {
		rsp.Offset = item.ID.Hex()
		rsp.Data = append(rsp.Data, &mcpentities.CronInfo{
			ID:        item.ID.Hex(),
			Name:      item.Name,
			Schedule:  item.Schedule,
			Content:   item.Content,
			Status:    int(item.Status),
			Creator:   item.Creator,
			CreatedAt: item.CreatedAt.Unix(),
		})
	}
	return nil, rsp, nil
}

func (a *Api) AddCronJob(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input mcpentities.AddCronJobReq,
) (*mcp.CallToolResult, mcpentities.AddCronJobRsp, error) {
	auth, err := utils.GetMcpAuth(ctx)
	if err != nil {
		return nil, mcpentities.AddCronJobRsp{}, err
	}

	if input.Name == "" || input.Spec == "" || input.Content == "" {
		return nil, mcpentities.AddCronJobRsp{}, errors.New("name, spec and content are required")
	}

	id, err := a.srv.AddCronJob(auth, input.Name, input.Spec, input.Content)
	if err != nil {
		return nil, mcpentities.AddCronJobRsp{}, err
	}
	return nil, mcpentities.AddCronJobRsp{ID: id.Hex()}, nil
}

func (a *Api) UpdateCronJob(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input mcpentities.UpdateCronJobReq,
) (*mcp.CallToolResult, any, error) {
	auth, err := utils.GetMcpAuth(ctx)
	if err != nil {
		return nil, nil, err
	}

	if input.ID == "" {
		return nil, nil, errors.New("id is required")
	}

	err = a.srv.UpdateCronJob(auth, input.ID, input.Name, input.Spec, input.Content, input.Status)
	if err != nil {
		return nil, nil, err
	}
	return nil, nil, nil
}

func (a *Api) DeleteCronJob(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input mcpentities.DeleteCronJobReq,
) (*mcp.CallToolResult, any, error) {
	auth, err := utils.GetMcpAuth(ctx)
	if err != nil {
		return nil, nil, err
	}

	if input.ID == "" {
		return nil, nil, errors.New("id is required")
	}

	err = a.srv.DeleteCronJob(auth, input.ID)
	if err != nil {
		return nil, nil, err
	}
	return nil, nil, nil
}
