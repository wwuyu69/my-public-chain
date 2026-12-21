package network

// 发现编号：M2-04（Medium）
// 漏洞点：network 的 gossip validator 对 DropButConsume 返回 ValidationIgnore 后，
//         仍把消息送入本地 networkPipe；共识签名预算耗尽后的消息正是走该分支继续本地处理。
// 复现前提：Pactus 基线源码；本文件位于 network 包；使用该包现有 makeTestNetwork 与 testConfig。
// 运行方式：将本文件复制到 Pactus 源码的 network/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3M2_04DropButConsumeQueuesLocalMessage$' -count=1 -timeout 60s -v ./network
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过。

import (
	"testing"

	lp2pps "github.com/libp2p/go-libp2p-pubsub"
	pubsubpb "github.com/libp2p/go-libp2p-pubsub/pb"
	lp2pcore "github.com/libp2p/go-libp2p/core"
	"github.com/stretchr/testify/require"
)

func TestM3M2_04DropButConsumeQueuesLocalMessage(t *testing.T) {
	net := makeTestNetwork(t, testConfig(), nil)
	defer net.Stop()

	validator := net.gossip.createValidator(
		TopicIDConsensus,
		func(*GossipMessage) PropagationPolicy { return DropButConsume },
	)

	payload := []byte("m3-consensus-payload")
	msg := &lp2pps.Message{
		Message: &pubsubpb.Message{Data: payload},
	}

	result := validator(t.Context(), lp2pcore.PeerID("m3-remote-peer"), msg)
	require.Equal(t, lp2pps.ValidationIgnore, result)

	event := shouldReceiveEvent(t, net, EventTypeGossip)
	gossipMsg, ok := event.(*GossipMessage)
	require.True(t, ok)
	require.Equal(t, payload, gossipMsg.Data)
	require.Equal(t, lp2pcore.PeerID("m3-remote-peer"), gossipMsg.From)
}
