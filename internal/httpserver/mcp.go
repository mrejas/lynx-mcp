package httpserver

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions explains the Lynx data model, which tool descriptions alone leave implicit.
const instructions = `IoT Open Lynx organizes data in three kinds of objects:
- installation: a site, such as a home or building. It owns devices and functions.
- device: a physical unit, such as a room sensor or a wall plug.
- function: something that can be measured or controlled, that is, the IoT data. For example, a room sensor (device) has the functions temperature, humidity, and TVOC, and a wall plug has power and an on/off switch. A function belongs to a device through meta.device_id.

On a device or function, type is its Lynx model type, for example zwave or temp. In search results, type is the kind of object (installation, device, or function) and model_type is the Lynx model type.

When users ask about sensors or units, they mean devices; answer with the devices and what each one measures. When users ask for a value, such as the temperature, read it from a function.

Every object has metadata (meta, or metadata in search results): key-value pairs where both keys and values are strings. Each customer chooses their own metadata keys, so keys differ between installations. Never assume a key exists; read the metadata in the results. Values are often in the customer's language rather than English, so search with words in that language.

A few metadata keys have a fixed meaning:
- name: the display name.
- device_id: on a function, the ID of the device it belongs to.
- topic_read: on a function, the topic where it reports its value.
- topic_write (or topic_write_<channel>): on a function, the topic used to control it.
- state_<name>, min, max: on a function, the allowed values when controlling.

Descriptive metadata, such as a room or location, is often set on the device and not on its functions. A function belongs to the place its device is in.

Typical workflow:
1. iot_search_objects with a free-text query surrounded by '*', for example *bedroom* for a room. Without '*' the query only matches values that start with it. The query also matches metadata values. Add installation_id to search only in that installation, or omit query to list everything in it. Use the metadata filter only when you already know the key.
2. If you found a device, get its functions with iot_get_object (type device).
3. iot_get_current_values for the latest value, or iot_get_history for older values, grouped in one series per topic. Use formatted when telling the user a value; it includes the unit or the state name, such as on or off. time is in UTC, and age_seconds tells how old the latest value is.
4. iot_get_object to see all metadata of a function before calling iot_control_function.

Most tools need both installation_id and a function or device id. Use the IDs from search results; never guess them.`

// version is set at build time with -ldflags "-X lynx-mcp/internal/httpserver.version=...".
var version = "dev"

func (s *Server) mcpHandler() http.Handler {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "lynx-mcp",
		Version: version,
	}, &mcp.ServerOptions{Instructions: instructions})

	searchObjectsTool, searchObjectsHandler := s.newSearchObjectsTool()
	mcp.AddTool(server, searchObjectsTool, searchObjectsHandler)

	getObjectTool, getObjectHandler := s.newGetObjectTool()
	mcp.AddTool(server, getObjectTool, getObjectHandler)

	listSchedulesTool, listSchedulesHandler := s.newListSchedulesTool()
	mcp.AddTool(server, listSchedulesTool, listSchedulesHandler)

	listAutomationsTool, listAutomationsHandler := s.newListAutomationsTool()
	mcp.AddTool(server, listAutomationsTool, listAutomationsHandler)

	controlFunctionTool, controlFunctionHandler := s.newControlFunctionTool()
	mcp.AddTool(server, controlFunctionTool, controlFunctionHandler)

	getHistoryTool, getHistoryHandler := s.newGetHistoryTool()
	mcp.AddTool(server, getHistoryTool, getHistoryHandler)

	getCurrentValuesTool, getCurrentValuesHandler := s.newGetCurrentValuesTool()
	mcp.AddTool(server, getCurrentValuesTool, getCurrentValuesHandler)

	getUserTool, getUserHandler := s.newGetUserTool()
	mcp.AddTool(server, getUserTool, getUserHandler)

	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		JSONResponse: true,
	})
}
