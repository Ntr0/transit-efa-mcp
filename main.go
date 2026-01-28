package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/muesli/goefa"
)

const (
	DefaultProviderURL = "https://efa.de/efa/"
	DefaultResultLimit = 10
)

func main() {
	s := server.NewMCPServer(
		"transit-efa-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	registerTools(s)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func registerTools(s *server.MCPServer) {
	// search_stops tool
	s.AddTool(
		mcp.NewTool("search_stops",
			mcp.WithDescription("Search for transit stops by name"),
			mcp.WithString("query",
				mcp.Required(),
				mcp.Description("Name or partial name of the stop to search for"),
			),
			mcp.WithString("provider_url",
				mcp.Description("EFA provider URL (default: https://efa.de/efa/)"),
			),
		),
		handleSearchStops,
	)

	// get_stop tool
	s.AddTool(
		mcp.NewTool("get_stop",
			mcp.WithDescription("Get details of a specific transit stop by ID"),
			mcp.WithNumber("stop_id",
				mcp.Required(),
				mcp.Description("The numeric ID of the stop"),
			),
			mcp.WithString("provider_url",
				mcp.Description("EFA provider URL (default: https://efa.de/efa/)"),
			),
		),
		handleGetStop,
	)

	// get_departures tool
	s.AddTool(
		mcp.NewTool("get_departures",
			mcp.WithDescription("Get upcoming departures from a transit stop"),
			mcp.WithNumber("stop_id",
				mcp.Required(),
				mcp.Description("The numeric ID of the stop"),
			),
			mcp.WithNumber("limit",
				mcp.Description("Maximum number of departures to return (default: 10)"),
			),
			mcp.WithString("provider_url",
				mcp.Description("EFA provider URL (default: https://efa.de/efa/)"),
			),
		),
		handleGetDepartures,
	)

	// plan_route tool
	s.AddTool(
		mcp.NewTool("plan_route",
			mcp.WithDescription("Plan a route between two transit stops"),
			mcp.WithNumber("origin_id",
				mcp.Required(),
				mcp.Description("The numeric ID of the origin stop"),
			),
			mcp.WithNumber("destination_id",
				mcp.Required(),
				mcp.Description("The numeric ID of the destination stop"),
			),
			mcp.WithString("departure_time",
				mcp.Description("Departure time in ISO 8601 format (default: now)"),
			),
			mcp.WithString("provider_url",
				mcp.Description("EFA provider URL (default: https://efa.de/efa/)"),
			),
		),
		handlePlanRoute,
	)
}

func getProvider(providerURL string) *goefa.Provider {
	if providerURL == "" {
		providerURL = DefaultProviderURL
	}
	return goefa.NewProvider(providerURL, true)
}

func handleSearchStops(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, err := request.RequireString("query")
	if err != nil {
		return mcp.NewToolResultError("query parameter is required"), nil
	}

	providerURL := request.GetString("provider_url", "")
	provider := getProvider(providerURL)

	stops, err := provider.FindStop(query)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to search stops: %v", err)), nil
	}

	result := make([]map[string]any, 0, len(stops))
	for _, stop := range stops {
		result = append(result, map[string]any{
			"id":               stop.ID,
			"name":             stop.Name,
			"locality":         stop.Locality,
			"latitude":         stop.Lat,
			"longitude":        stop.Lng,
			"is_transfer_stop": stop.IsTransferStop,
		})
	}

	jsonResult, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonResult)), nil
}

func handleGetStop(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	stopID, err := request.RequireInt("stop_id")
	if err != nil {
		return mcp.NewToolResultError("stop_id parameter is required"), nil
	}

	providerURL := request.GetString("provider_url", "")
	provider := getProvider(providerURL)

	stop, err := provider.Stop(stopID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to get stop: %v", err)), nil
	}

	result := map[string]any{
		"id":               stop.ID,
		"name":             stop.Name,
		"locality":         stop.Locality,
		"latitude":         stop.Lat,
		"longitude":        stop.Lng,
		"is_transfer_stop": stop.IsTransferStop,
	}

	jsonResult, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonResult)), nil
}

func handleGetDepartures(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	stopID, err := request.RequireInt("stop_id")
	if err != nil {
		return mcp.NewToolResultError("stop_id parameter is required"), nil
	}

	limit := request.GetInt("limit", DefaultResultLimit)
	providerURL := request.GetString("provider_url", "")
	provider := getProvider(providerURL)

	departures, err := provider.Departures(stopID, time.Now(), limit)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to get departures: %v", err)), nil
	}

	result := make([]map[string]any, 0, len(departures))
	for _, dep := range departures {
		result = append(result, map[string]any{
			"countdown":     dep.CountDown,
			"platform":      dep.Platform,
			"platform_name": dep.PlatformName,
			"stop_id":       dep.StopID,
			"stop_name":     dep.StopName,
			"datetime":      dep.DateTime.Format(time.RFC3339),
			"line": map[string]any{
				"number":         dep.ServingLine.Number,
				"direction":      dep.ServingLine.Direction,
				"destination_id": dep.ServingLine.DestStopID,
				"mot_type":       dep.ServingLine.MotType.String(),
			},
		})
	}

	jsonResult, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonResult)), nil
}

func handlePlanRoute(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	originID, err := request.RequireInt("origin_id")
	if err != nil {
		return mcp.NewToolResultError("origin_id parameter is required"), nil
	}

	destID, err := request.RequireInt("destination_id")
	if err != nil {
		return mcp.NewToolResultError("destination_id parameter is required"), nil
	}

	departureTime := time.Now()
	if timeStr := request.GetString("departure_time", ""); timeStr != "" {
		parsed, err := time.Parse(time.RFC3339, timeStr)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("invalid departure_time format (use ISO 8601): %v", err)), nil
		}
		departureTime = parsed
	}

	providerURL := request.GetString("provider_url", "")
	provider := getProvider(providerURL)

	routes, err := provider.Route(originID, destID, departureTime)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to plan route: %v", err)), nil
	}

	result := make([]map[string]any, 0, len(routes))
	for _, route := range routes {
		trips := make([]map[string]any, 0, len(route.Trips))
		for _, trip := range route.Trips {
			trips = append(trips, map[string]any{
				"origin_id":            trip.OriginID,
				"origin_platform":      trip.OriginPlatform,
				"destination_id":       trip.DestinationID,
				"destination_platform": trip.DestinationPlatform,
				"departure_time":       trip.DepartureTime.Format(time.RFC3339),
				"arrival_time":         trip.ArrivalTime.Format(time.RFC3339),
				"transport": map[string]any{
					"name":     trip.MeansOfTransport.Name,
					"number":   trip.MeansOfTransport.Number,
					"mot_type": trip.MeansOfTransport.MotType.String(),
				},
			})
		}

		result = append(result, map[string]any{
			"origin_id":      route.OriginID,
			"destination_id": route.DestinationID,
			"departure_time": route.DepartureTime.Format(time.RFC3339),
			"arrival_time":   route.ArrivalTime.Format(time.RFC3339),
			"trips":          trips,
		})
	}

	jsonResult, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal result: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonResult)), nil
}
