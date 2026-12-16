package welcomer

import (
	"context"
	"fmt"
	"time"

	"github.com/WelcomerTeam/Discord/discord"
	sandwich_daemon "github.com/WelcomerTeam/Sandwich-Daemon"
	sandwich "github.com/WelcomerTeam/Sandwich-Daemon/proto"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/WelcomerTeam/Welcomer/welcomer-core/telemetry"
	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v4/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

var DefaultManagerName string

func SetupDefaultManagerName(name string) {
	DefaultManagerName = name
}

var GRPCConnection *grpc.ClientConn

func SetupGRPCConnection(host string, opts ...grpc.DialOption) {
	var err error

	dialOptions := append([]grpc.DialOption(nil), opts...)
	if telemetry.Enabled() {
		dialOptions = append(dialOptions, grpc.WithStatsHandler(otelgrpc.NewClientHandler()))
	}
	GRPCConnection, err = grpc.NewClient(host, dialOptions...)
	if err != nil {
		panic(fmt.Sprintf(`grpc.NewClient(%s): %v`, host, err.Error()))
	}
}

var RESTInterface discord.RESTInterface

func SetupRESTInterface(restInterface discord.RESTInterface) {
	RESTInterface = restInterface
}

var SandwichClient sandwich.SandwichClient

func SetupSandwichClient() {
	SandwichClient = sandwich.NewSandwichClient(GRPCConnection)
}

var Pool *pgxpool.Pool

var Queries *database.Queries

func SetupDatabase(ctx context.Context, connectionString string) {
	var err error

	Pool, err = pgxpool.Connect(ctx, connectionString)
	if err != nil {
		panic(fmt.Sprintf(`pgxpool.Connect(%s): %v`, connectionString, err.Error()))
	}

	Queries = database.New(telemetry.InstrumentDBTX(Pool))
}

var PusherGuildScience *PushGuildScienceHandler

func SetupPusherGuildScience(limit int) func(ctx context.Context, interval time.Duration) {
	PusherGuildScience = NewPushGuildScienceHandler(limit)

	return PusherGuildScience.Run
}

var PusherIngestMessageEvents *PushIngestMessageEventsHandler

func SetupPusherIngestMessageEvents(limit int) func(ctx context.Context, interval time.Duration) {
	PusherIngestMessageEvents = NewPushIngestMessageEventsHandler(limit)

	return PusherIngestMessageEvents.Run
}

var DedupeProvider sandwich_daemon.DedupeProvider

func SetupDedupeProvider(provider sandwich_daemon.DedupeProvider) {
	DedupeProvider = provider
}

var RedisClient *redis.Client

func SetupRedisClient(addr string) {
	RedisClient = redis.NewClient(&redis.Options{
		Addr: addr,
	})
}
