package firewall

// 发现编号：F-01（High）
// 漏洞点：防火墙 AllowConsensusRequest 对非当前高度提案跳过签名检查并返回
//         signatureNotChecked，即使提案签名与 proposer 不匹配也会得到 Propagate。
// 复现前提：Pactus 基线源码；本文件位于 sync/firewall 包，依赖该包现有测试辅助函数。
// 运行方式：将本文件复制到 Pactus 源码的 sync/firewall/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3F01FutureProposalPassesFirewall$' -count=1 -timeout 60s -v ./sync/firewall
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过。

import (
	"testing"

	"github.com/pactus-project/pactus/network"
	"github.com/pactus-project/pactus/sync/bundle/message"
	"github.com/pactus-project/pactus/types/proposal"
	"github.com/pactus-project/pactus/types/protocol"
	"github.com/pactus-project/pactus/util/testsuite"
	"github.com/stretchr/testify/require"
)

func TestM3F01FutureProposalPassesFirewall(t *testing.T) {
	td, keys, currentHeight := setupCommitteeCheck(t)

	futureHeight := currentHeight + 1
	blk, _ := td.GenerateTestBlock(
		futureHeight,
		testsuite.BlockWithProposer(keys[0].Address()),
	)
	prop := proposal.NewProposal(futureHeight, 0, blk)
	td.HelperSignProposal(keys[1], prop) // 与 proposer 不匹配的签名，用于证明当前高度之外未验签

	msg := message.NewProposalMessage(prop)
	msg.ProtocolVersion = protocol.ProtocolVersionLatest

	require.Equal(
		t,
		network.Propagate,
		td.firewall.AllowConsensusRequest(consensusGossip(t, td, msg)),
	)
}
