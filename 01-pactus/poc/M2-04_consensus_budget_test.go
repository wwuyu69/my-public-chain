package firewall

// 发现编号：M2-04（Medium）
// 漏洞点：共识签名检查预算按 peer 每秒 100 条计数；当前高度伪造投票在前 100 条由防火墙验签并 Drop，
//         超出预算后返回 DropButConsume，消息随后仍进入本地处理路径（见 M2-04_drop_but_consume_test.go）。
// 复现前提：Pactus 基线源码；本文件位于 sync/firewall 包；目标节点为当前委员会 validator，consensus 活跃。
// 运行方式：将本文件复制到 Pactus 源码的 sync/firewall/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3M2_04ConsensusBudgetReturnsDropButConsume$' -count=1 -timeout 60s -v ./sync/firewall
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过。

import (
	"testing"
	"time"

	"github.com/pactus-project/pactus/network"
	"github.com/pactus-project/pactus/sync/bundle/message"
	"github.com/pactus-project/pactus/sync/peerset/peer"
	"github.com/pactus-project/pactus/types/vote"
	"github.com/pactus-project/pactus/util/ratelimit"
	"github.com/stretchr/testify/require"
)

func TestM3M2_04ConsensusBudgetReturnsDropButConsume(t *testing.T) {
	td, keys, height := setupCommitteeCheck(t)
	td.firewall.peerSignatureChecks = ratelimit.NewKeyedRateLimit[peer.ID](
		maxSignatureChecksPerPeer, time.Hour, maxRateLimitedPeers)

	for i := 0; i < maxSignatureChecksPerPeer; i++ {
		vte := vote.NewPrecommitVote(td.RandHash(), height, 0, keys[1].Address())
		td.HelperSignVote(keys[2], vte)

		require.Equal(
			t,
			network.Drop,
			td.firewall.AllowConsensusRequest(consensusGossip(t, td, message.NewVoteMessage(vte))),
		)
	}

	vte := vote.NewPrecommitVote(td.RandHash(), height, 0, keys[1].Address())
	td.HelperSignVote(keys[2], vte)
	require.Equal(
		t,
		network.DropButConsume,
		td.firewall.AllowConsensusRequest(consensusGossip(t, td, message.NewVoteMessage(vte))),
	)
}
