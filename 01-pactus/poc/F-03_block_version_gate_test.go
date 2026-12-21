package state

// 发现编号：F-03（High）
// 漏洞点：区块版本升级的委员会支持率门槛只在 proposer 端检查，ValidateBlock 和 CommitBlock
//         不强制该门槛；支持率不足 75% 时，当前版本 + 1 的区块仍被接受并推进 params.BlockVersion。
// 复现前提：Pactus 基线源码；本文件位于 state 包；当前 BlockVersion 为协议最新版本减 1，合成委员会支持率不足。
// 运行方式：将本文件复制到 Pactus 源码的 state/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3F03BlockVersionUpgradeBypass$' -count=1 -timeout 60s -v ./state
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过。

import (
	"testing"

	"github.com/pactus-project/pactus/types/block"
	"github.com/pactus-project/pactus/types/protocol"
	"github.com/stretchr/testify/require"
)

func TestM3F03BlockVersionUpgradeBypass(t *testing.T) {
	td := setupWithVersion(t, protocol.ProtocolVersionLatest-1)
	td.fakeTxPool.EXPECT().
		PrepareBlockTransactions().
		Return(block.Txs{}).
		AnyTimes()

	// 先按正常提议流程构造一个当前版本的模板区块。
	template, _ := td.makeBlockAndCertificate(t, 0)

	// 保留有效状态根、前证书和交易，仅把版本改成当前尚未达到门控的版本。
	forced := rebuildBlock(template, protocol.ProtocolVersionLatest, template.Transactions())
	cert := td.makeCertificateAndSign(t, forced.Hash(), 0)

	require.False(t, td.state.committee.SupportProtocolVersion(protocol.ProtocolVersionLatest))
	require.NoError(t, td.state.ValidateBlock(forced, 0))
	require.NoError(t, td.state.CommitBlock(forced, cert))
	require.Equal(t, protocol.ProtocolVersionLatest, td.state.Params().BlockVersion)
}
