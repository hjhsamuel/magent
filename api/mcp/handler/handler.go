package handler

import (
	"net/http"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/hjhsamuel/magent/api/mcp/middleware"
	"github.com/hjhsamuel/magent/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Api struct {
	mcpSvc *mcp.Server
	srv    *service.Service
}

func NewHandler(srv *service.Service) *mcp.StreamableHTTPHandler {
	server := mcp.NewServer(&mcp.Implementation{
		Name:        "cronjob",
		Version:     "1.0.0",
		Description: "The cronjob manager of agent",
	}, nil)

	api := &Api{
		srv:    srv,
		mcpSvc: server,
	}
	server.AddReceivingMiddleware(middleware.AuthenticateToolCall)
	initCron(api)

	return mcp.NewStreamableHTTPHandler(
		func(req *http.Request) *mcp.Server {
			return api.mcpSvc
		},
		&mcp.StreamableHTTPOptions{
			Stateless: true,
		},
	)
}

func InputSchema(properties map[string]*jsonschema.Schema) *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:       "object",
		Properties: properties,
	}
}

func initCron(api *Api) {
	name := &jsonschema.Schema{
		Type:        "string",
		Description: "Brief summary of what the job does. You can summarize content to create it. Users see this name, so write it clearly in the language of the current conversation.",
	}
	content := &jsonschema.Schema{
		Type:        "string",
		Description: "Message sent to the agent with instructions to follow each time the job runs. Users also see this message, so write it clearly in the language of the current conversation.",
	}
	id := &jsonschema.Schema{
		Type:        "string",
		Description: "Job ID returned by get_cronjob_list for the current user.",
	}
	status := &jsonschema.Schema{
		Type:        "integer",
		Description: "Job status. Use 0 for online (scheduled) or 1 for offline (paused).",
	}
	spec := &jsonschema.Schema{
		Type: "string",
		Description: "Supply a nonblank schedule. A cron schedule has six fields in order: second, minute, hour, day of month, month, and day of week. '0 0 9 * * *' runs daily at 09:00.\n" +
			"In a cron field, '*' or '?' matches any value, '-' specifies an inclusive range (1-5 in day of week means Monday through Friday), " +
			"',' lists values (1,15 in day of month means the 1st and 15th), and '/' sets a step (*/15 in the minute field means minutes 0, 15, 30, and 45).\n" +
			"Use '@every 30m' for a 30-minute interval. In @daily, @weekly, and @monthly schedules, ':' separates hours and minutes, and ',' can list times, as in '@daily 09:00,17:30'. " +
			"Only the day field of @monthly accepts 'L' for the last day of the month and 'L-N' for N days before it (N from 0 to 30). For example, '@monthly L-1 09:00' runs at 09:00 on the second-to-last day.",
		Examples: []any{"0 0 9 * * *", "@every 30m", "@daily 0:00,12:00", "@weekly 1-5 9:00", "@monthly L 5:00"},
	}

	mcp.AddTool(api.mcpSvc, &mcp.Tool{
		Name:        "get_cronjob_list",
		Description: "List the current user's cron jobs in ascending job ID order. Returns one page in data and a cursor in offset. Omit status to include both online and offline jobs.",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"offset": {
					Type:        "string",
					Description: "Omit for the first page or pass an empty string. For the next page, pass the offset returned by the previous call.",
				},
				"limit": {
					Type:        "integer",
					Description: "Maximum number of jobs to return per page. Must be between 1 and 50 inclusive.",
				},
				"status": status,
			},
			Required: []string{"limit"},
		},
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, api.GetCronList)

	mcp.AddTool(api.mcpSvc, &mcp.Tool{
		Name:        "add_cronjob",
		Description: "Create and enable a cron job for the current user. Returns the new job ID. Supply name, spec, and content. Each successful call creates a separate job.",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"name":    name,
				"spec":    spec,
				"content": content,
			},
			Required: []string{"name", "spec", "content"},
		},
	}, api.AddCronJob)

	mcp.AddTool(api.mcpSvc, &mcp.Tool{
		Name:        "update_cronjob",
		Description: "Update a cron job owned by the current user. Supply id and at least one of name, spec, content, or status. Omitted fields keep their current values. Returns no content on success.",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"id":      id,
				"name":    name,
				"spec":    spec,
				"content": content,
				"status":  status,
			},
			Required: []string{"id"},
		},
	}, api.UpdateCronJob)

	mcp.AddTool(api.mcpSvc, &mcp.Tool{
		Name:        "delete_cronjob",
		Description: "Permanently delete a cron job owned by the current user and remove its schedule. To pause it instead, call update_cronjob with status set to 1. Returns no content on success.",
		InputSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"id": id,
			},
			Required: []string{"id"},
		},
		Annotations: &mcp.ToolAnnotations{DestructiveHint: jsonschema.Ptr(true)},
	}, api.DeleteCronJob)
}
