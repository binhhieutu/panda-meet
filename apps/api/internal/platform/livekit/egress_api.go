package livekit

import (
	"context"
	"net/http"

	livekitauth "github.com/livekit/protocol/auth"
	livekitproto "github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/utils/xtwirp"
	"github.com/livekit/server-sdk-go/v2/signalling"
	"github.com/twitchtv/twirp"
)

type liveKitEgressAPI struct {
	client    livekitproto.Egress
	apiKey    string
	apiSecret string
}

func newLiveKitEgressAPI(serverURL string, apiKey string, apiSecret string) *liveKitEgressAPI {
	client := livekitproto.NewEgressProtobufClient(
		liveKitHTTPURL(serverURL),
		&http.Client{},
		xtwirp.DefaultClientOptions()...,
	)
	return &liveKitEgressAPI{client: client, apiKey: apiKey, apiSecret: apiSecret}
}

func (a *liveKitEgressAPI) StartRoomCompositeEgress(ctx context.Context, req *livekitproto.RoomCompositeEgressRequest) (*livekitproto.EgressInfo, error) {
	ctx, err := a.withRecordAuth(ctx)
	if err != nil {
		return nil, err
	}
	return a.client.StartRoomCompositeEgress(ctx, req)
}

func (a *liveKitEgressAPI) StopEgress(ctx context.Context, req *livekitproto.StopEgressRequest) (*livekitproto.EgressInfo, error) {
	ctx, err := a.withRecordAuth(ctx)
	if err != nil {
		return nil, err
	}
	return a.client.StopEgress(ctx, req)
}

func (a *liveKitEgressAPI) withRecordAuth(ctx context.Context) (context.Context, error) {
	token, err := livekitauth.NewAccessToken(a.apiKey, a.apiSecret).
		SetVideoGrant(&livekitauth.VideoGrant{RoomRecord: true}).
		ToJWT()
	if err != nil {
		return nil, err
	}

	headers, _ := twirp.HTTPRequestHeaders(ctx)
	if headers != nil {
		headers = headers.Clone()
	} else {
		headers = make(http.Header)
	}
	for name, values := range signalling.NewHTTPHeaderWithToken(token) {
		for _, value := range values {
			headers.Add(name, value)
		}
	}
	return twirp.WithHTTPRequestHeaders(ctx, headers)
}

func liveKitHTTPURL(serverURL string) string {
	return signalling.ToHttpURL(serverURL)
}
