package scalingo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Scalingo/go-scalingo/v11"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
)

const matrixKeyRegion = "region"
const defaultScalingoRegion = "osc-fr1"

func connect(ctx context.Context, d *plugin.QueryData) (*scalingo.Client, error) {
	region := d.EqualsQualString(matrixKeyRegion)
	if region == "" {
		region = defaultScalingoRegion
	}

	// get scalingo client from cache
	cacheKey := fmt.Sprintf("scalingo-%s", region)
	if cachedData, ok := d.ConnectionCache.Get(ctx, cacheKey); ok {
		return cachedData.(*scalingo.Client), nil
	}

	token := os.Getenv("SCALINGO_TOKEN")

	scalingoConfig := GetConfig(d.Connection)
	if scalingoConfig.Token != nil {
		token = *scalingoConfig.Token
	}

	if token == "" {
		return nil, errors.New("'token' must be set in the connection configuration. Edit your connection configuration file or set the SCALINGO_TOKEN environment variable and then restart Steampipe")
	}

	config := scalingo.ClientConfig{
		APIToken: token,
		Region:   region,
		Timeout:  -1,
	}
	client, err := scalingo.New(ctx, config)

	if err != nil {
		return nil, err
	}

	// Save to cache
	err = d.ConnectionCache.Set(ctx, cacheKey, client)
	if err != nil {
		return nil, err
	}

	return client, nil
}

// eventsLowerBound returns the most restrictive lower bound on created_at
// from the query quals (>, >=, =), or the zero time if there is none.
// Events are returned newest first by the API, so listing can stop at the
// first event older than this bound.
func eventsLowerBound(d *plugin.QueryData) time.Time {
	var since time.Time
	if q := d.Quals["created_at"]; q != nil {
		for _, qual := range q.Quals {
			t := qual.Value.GetTimestampValue().AsTime()
			if since.IsZero() || t.After(since) {
				since = t
			}
		}
	}
	return since
}

func BuildRegionList(ctx context.Context, d *plugin.QueryData) []map[string]interface{} {
	// cache matrix
	cacheKey := "RegionListMatrix"
	if cachedData, ok := d.ConnectionCache.Get(ctx, cacheKey); ok {
		return cachedData.([]map[string]interface{})
	}

	var regions []string

	// retrieve regions from connection config
	scalingoConfig := GetConfig(d.Connection)

	// handle compatibility with the old region configuration
	if scalingoConfig.Region != nil {
		regions = append(regions, *scalingoConfig.Region)
	}

	// Get only the regions as required by config file
	if len(*scalingoConfig.Regions) > 0 {
		regions = *scalingoConfig.Regions
	}

	if len(regions) > 0 {
		matrix := make([]map[string]interface{}, len(regions))
		for i, region := range regions {
			matrix[i] = map[string]interface{}{matrixKeyRegion: region}
		}

		// set cache
		err := d.ConnectionCache.Set(ctx, cacheKey, matrix)
		if err != nil {
			return nil
		}

		return matrix
	}

	matrix := []map[string]interface{}{
		{matrixKeyRegion: defaultScalingoRegion},
	}

	// set cache
	err := d.ConnectionCache.Set(ctx, cacheKey, matrix)
	if err != nil {
		return nil
	}
	return matrix
}
