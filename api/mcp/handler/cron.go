package handler

import (
	"context"
	"errors"

	"github.com/hjhsamuel/magent/api/mcp/entities"
	"github.com/hjhsamuel/magent/api/utils"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (a *Api) GetCronList(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input entities.GetCronListReq,
) (*mcp.CallToolResult, entities.GetCronListRsp, error) {
	auth, err := utils.GetMcpAuth(ctx)
	if err != nil {
		return nil, entities.GetCronListRsp{}, err
	}

	if input.Limit < 1 || input.Limit > 50 {
		return nil, entities.GetCronListRsp{}, errors.New("limit must be from 1 to 50")
	}

	objs, err := a.srv.GetCronList(auth, input.Offset, input.Limit, input.Status)
	if err != nil {
		return nil, entities.GetCronListRsp{}, err
	}

	rsp := entities.GetCronListRsp{
		Offset: input.Offset,
		Data:   make([]*entities.CronInfo, 0, len(objs)),
	}
	for _, item := range objs {
		rsp.Offset = item.ID.Hex()
		rsp.Data = append(rsp.Data, &entities.CronInfo{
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
	input entities.AddCronJobReq,
) (*mcp.CallToolResult, entities.AddCronJobRsp, error) {
	auth, err := utils.GetMcpAuth(ctx)
	if err != nil {
		return nil, entities.AddCronJobRsp{}, err
	}

	if input.Name == "" || input.Spec == "" || input.Content == "" {
		return nil, entities.AddCronJobRsp{}, errors.New("name, spec and content are required")
	}

	id, err := a.srv.AddCronJob(auth, input.Name, input.Spec, input.Content)
	if err != nil {
		return nil, entities.AddCronJobRsp{}, err
	}
	return nil, entities.AddCronJobRsp{ID: id.Hex()}, nil
}

func (a *Api) UpdateCronJob(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input entities.UpdateCronJobReq,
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
	input entities.DeleteCronJobReq,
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
