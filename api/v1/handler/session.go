package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hjhsamuel/magent/api/utils"
	"github.com/hjhsamuel/magent/api/v1/entities"
	"github.com/hjhsamuel/magent/internal/codex"
)

// Stream 订阅会话事件流。
// @Summary 订阅会话事件流
// @Tags session
// @Produce text/event-stream,json
// @Param id query string false "会话 ID，留空时创建会话"
// @Param seq query uint64 false "SSE 事件序号"
// @Success 200 {string} string "SSE 事件流"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/stream [get]
func (a *Api) Stream(ctx *gin.Context) {
	var req entities.StreamReq
	_ = ctx.ShouldBindQuery(&req)

	auth, _ := utils.GetAuth(ctx)
	err := a.srv.Listen(ctx, auth, req.ID, req.Seq)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
	}
}

// Chat 发送会话消息。
// @Summary 发送会话消息
// @Tags session
// @Accept json
// @Produce json
// @Param id path string true "会话 ID"
// @Param body body entities.ChatReq true "消息内容"
// @Success 200 {object} utils.Response{data=string}
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/{id}/chat [post]
func (a *Api) Chat(ctx *gin.Context) {
	var req entities.ChatReq
	_ = ctx.ShouldBindUri(&req)
	_ = ctx.ShouldBindJSON(&req)

	if req.ID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id is required",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	err := a.srv.Chat(auth, req.ID, req.Content)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
	} else {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: "OK",
		})
	}
}

// Approval 提交审批结果。
// @Summary 提交审批结果
// @Tags session
// @Accept json
// @Produce json
// @Param id path string true "会话 ID"
// @Param body body entities.ApprovalReq true "审批结果及内容"
// @Success 200 {object} utils.Response{data=string}
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/{id}/approval [post]
func (a *Api) Approval(ctx *gin.Context) {
	var req entities.ApprovalReq
	_ = ctx.ShouldBindUri(&req)
	_ = ctx.ShouldBindJSON(&req)

	if req.ID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id is required",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	err := a.srv.Approve(auth, req.ID, req.Info.ID, req.Accept, req.Info.Method, req.Info.Params)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
	} else {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: "OK",
		})
	}
}

// Cancel 中断会话中正在执行的轮次。
// @Summary 中断当前轮次
// @Tags session
// @Produce json
// @Param id path string true "会话 ID"
// @Success 200 {object} utils.Response{data=string} "中断请求已确认"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/{id}/cancel [post]
func (a *Api) Cancel(ctx *gin.Context) {
	var req entities.CancelReq
	_ = ctx.ShouldBindUri(&req)

	if req.ID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id is required",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	err := a.srv.Cancel(auth, req.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
	} else {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: "OK",
		})
	}
}

// ReadMcpResource 读取会话中 MCP Apps 工具调用关联的 UI 资源。
// @Summary 读取 MCP Apps 资源
// @Tags session
// @Accept json
// @Produce json
// @Param id path string true "会话 ID"
// @Param body body entities.ReadMcpResourceReq true "mcp_app 事件中的 id、server 和 uri"
// @Success 200 {object} utils.Response{data=entities.ReadMcpResourceRsp}
// @Router /magent/v1/session/{id}/mcp/resource/read [post]
func (a *Api) ReadMcpResource(ctx *gin.Context) {
	var req entities.ReadMcpResourceReq
	_ = ctx.ShouldBindUri(&req)
	_ = ctx.ShouldBindJSON(&req)

	if req.ID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id is required",
		})
		return
	}
	if req.CallID == "" || req.Server == "" || req.URI == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: call_id, server, uri are required",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	result, err := a.srv.ReadMcpResource(auth, req.ID, req.CallID, req.Server, req.URI)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	rsp := make([]*entities.McpResource, 0, len(result.Contents))
	for _, item := range result.Contents {
		rsp = append(rsp, &entities.McpResource{
			URI:      item.URI,
			MimeType: item.MimeType,
			Text:     item.Text,
			Blob:     item.Blob,
			Meta:     item.Meta,
		})
	}
	var id string
	if result.OriginCallID != nil {
		id = *result.OriginCallID
	}
	ctx.JSON(http.StatusOK, utils.Response{
		Code: http.StatusOK,
		Data: &entities.ReadMcpResourceRsp{
			ID:        id,
			Resources: rsp,
		},
	})
}

// McpToolCall 调用当前会话中的 MCP 工具。
// @Summary 调用 MCP 工具
// @Tags session
// @Accept json
// @Produce json
// @Param id path string true "会话 ID"
// @Param body body entities.McpToolCallReq true "工具调用参数"
// @Success 200 {object} utils.Response{data=entities.McpToolCallRsp}
// @Router /magent/v1/session/{id}/mcp/tool/call [post]
func (a *Api) McpToolCall(ctx *gin.Context) {
	var req entities.McpToolCallReq
	_ = ctx.ShouldBindUri(&req)
	_ = ctx.ShouldBindJSON(&req)

	if req.ID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id is required",
		})
		return
	}
	if req.Server == "" || req.Tool == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: server, tool are required",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	result, err := a.srv.McpToolCall(
		auth,
		req.ID,
		&codex.McpServerToolCallParams{
			Server:    req.Server,
			Tool:      req.Tool,
			Arguments: req.Arguments,
			Meta:      req.Meta,
		},
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, utils.Response{
		Code: http.StatusOK,
		Data: &entities.McpToolCallRsp{
			Content:           result.Content,
			StructuredContent: result.StructuredContent,
			IsError:           result.IsError,
			Meta:              result.Meta,
		},
	})
}

// AppendModelContext 将 MCP 工具调用的上下文追加到会话。
// @Summary 追加模型上下文
// @Description call_id 为必填项。content 和 structured_content 至少提供一项，content 目前仅支持文本条目。
// @Tags session
// @Accept json
// @Produce json
// @Param id path string true "会话 ID"
// @Param turn_id path string true "轮次 ID"
// @Param body body entities.AppendModelContextReq true "模型上下文"
// @Success 200 {object} utils.Response{data=string} "追加成功，data 为 OK"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/{id}/turn/{turn_id}/context [post]
func (a *Api) AppendModelContext(ctx *gin.Context) {
	var req entities.AppendModelContextReq
	_ = ctx.ShouldBindUri(&req)
	_ = ctx.ShouldBindJSON(&req)

	if req.ID == "" || req.TurnID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id and turn_id are required",
		})
		return
	}
	if req.CallID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: call_id is required",
		})
		return
	}
	if len(req.Content) == 0 && len(req.StructuredContent) == 0 {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: at least one content or structured_content is required",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	err := a.srv.AppendModelContextFromMcp(auth, req.ID, req.TurnID, req.CallID, req.Content, req.StructuredContent)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
	} else {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: "OK",
		})
	}
}

// GetSessionList 获取会话列表。
// @Summary 获取会话列表
// @Tags session
// @Produce json
// @Param offset query string false "分页游标"
// @Param limit query int true "每页数量" minimum(1) maximum(50)
// @Success 200 {object} utils.Response{data=entities.GetSessionListRsp}
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/list [get]
func (a *Api) GetSessionList(ctx *gin.Context) {
	var req entities.GetSessionListReq
	_ = ctx.ShouldBindQuery(&req)

	if req.Limit <= 0 || req.Limit > 50 {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: limit is out of range, expect (0, 50]",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	objs, err := a.srv.GetSessionList(auth, req.Offset, req.Limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	rsp := &entities.GetSessionListRsp{
		Offset: req.Offset,
		Data:   make([]*entities.SessionBase, 0, len(objs)),
	}
	if len(objs) == 0 {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: rsp,
		})
		return
	}

	rsp.Offset = objs[0].ID.Hex()
	for _, item := range objs {
		rsp.Data = append(rsp.Data, &entities.SessionBase{
			ID:        item.ID.Hex(),
			Name:      item.Name,
			Status:    int(item.Status),
			CreatedAt: item.CreatedAt.Unix(),
			UpdatedAt: item.UpdatedAt.Unix(),
		})
	}
	ctx.JSON(http.StatusOK, utils.Response{
		Code: http.StatusOK,
		Data: rsp,
	})
}

// GetTurns 获取会话轮次。
// @Summary 获取会话轮次
// @Tags session
// @Produce json
// @Param id path string true "会话 ID"
// @Param offset query string false "分页游标"
// @Param limit query int true "每页数量" minimum(1) maximum(10)
// @Success 200 {object} utils.Response{data=entities.GetTurnsRsp}
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/{id}/turns [get]
func (a *Api) GetTurns(ctx *gin.Context) {
	var req entities.GetTurnsReq
	_ = ctx.ShouldBindUri(&req)
	_ = ctx.ShouldBindQuery(&req)

	if req.ID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id is required",
		})
		return
	}
	if req.Limit <= 0 || req.Limit > 10 {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: limit is out of range, expect (0, 10]",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	objs, err := a.srv.GetTurns(auth, req.ID, req.Offset, req.Limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	rsp := &entities.GetTurnsRsp{
		Offset: req.Offset,
		Data:   make([]*entities.TurnBase, 0, len(objs)),
	}
	if len(objs) == 0 {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: rsp,
		})
		return
	}

	rsp.Offset = objs[0].ID.Hex()
	for _, item := range objs {
		info := &entities.TurnBase{
			ID:       item.ID.Hex(),
			Messages: make([]*entities.Message, 0, len(item.Messages)),
		}
		for _, elem := range item.Messages {
			message := &entities.Message{
				Role:      string(elem.Role),
				Content:   elem.Content,
				CreatedAt: elem.CreatedAt.Unix(),
				Disable:   elem.Disable,
			}
			if elem.McpApp != nil {
				message.McpApp = &entities.McpApp{
					ID:        elem.McpApp.ID,
					Server:    elem.McpApp.Server,
					Tool:      elem.McpApp.Tool,
					Uri:       elem.McpApp.Uri,
					Arguments: elem.McpApp.Arguments,
					Result:    elem.McpApp.Result,
					Mode:      elem.McpApp.Mode,
				}
			}
			info.Messages = append(info.Messages, message)
		}
		rsp.Data = append(rsp.Data, info)
	}
	ctx.JSON(http.StatusOK, utils.Response{
		Code: http.StatusOK,
		Data: rsp,
	})
}

// DelSession 接收删除会话请求。
// @Summary 删除会话
// @Description 当前仅校验会话 ID，校验通过后返回空响应，会话仍然保留。
// @Tags session
// @Produce json
// @Param id path string true "会话 ID"
// @Success 200 "空响应"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Router /magent/v1/session/{id} [delete]
func (a *Api) DelSession(ctx *gin.Context) {
	var req entities.DelSessionReq
	_ = ctx.ShouldBindUri(&req)

	if req.ID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id is required",
		})
		return
	}

	auth, _ := utils.GetAuth(ctx)
	err := a.srv.DeleteSession(auth, req.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
	} else {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: "OK",
		})
	}
}

// GetTurnItems 获取指定会话轮次的事件流。
// @Summary 获取会话轮次事件流
// @Description 通过 SSE 返回指定轮次的条目，成功结束时写入 data 为 "OK" 的 JSON 响应。
// @Tags session
// @Produce text/event-stream,json
// @Param id path string true "会话 ID"
// @Param turn_id path string true "轮次 ID"
// @Success 200 {string} string "轮次条目的 SSE 事件流"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "身份验证失败"
// @Failure 500 {object} utils.Response "服务内部错误"
// @Router /magent/v1/session/{id}/turn/{turn_id}/items [get]
func (a *Api) GetTurnItems(ctx *gin.Context) {
	var req entities.GetTurnItemsReq
	_ = ctx.ShouldBindUri(&req)

	if req.ID == "" || req.TurnID == "" {
		ctx.JSON(http.StatusBadRequest, utils.Response{
			Code:    http.StatusBadRequest,
			Message: "invalid params: id and turn_id are required",
		})
		return
	}

	err := a.srv.GetTurnItems(ctx, req.ID, req.TurnID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.Response{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
	} else {
		ctx.JSON(http.StatusOK, utils.Response{
			Code: http.StatusOK,
			Data: "OK",
		})
	}
}
