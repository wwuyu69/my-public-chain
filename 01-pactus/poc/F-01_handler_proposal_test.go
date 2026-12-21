package sync

// 发现编号：F-01（High）
// 漏洞点：handler_proposal 在 SetProposal 后无条件调用 UpdateValidatorProtocolVersion；
//         未来高度提案的外层 ProtocolVersion 未纳入 Proposal 签名，可改写目标 validator 的协议版本。
// 复现前提：Pactus 基线源码；本文件位于 sync 包，目标地址为委员会成员，提案高度高于当前共识高度。
// 运行方式：将本文件复制到 Pactus 源码的 sync/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3F01FutureProposalUpdatesProtocolVersion$' -count=1 -timeout 60s -v ./sync
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过。

import (
	"testing"

	"github.com/pactus-project/pactus/crypto"
	"github.com/pactus-project/pactus/sync/bundle/message"
	"github.com/pactus-project/pactus/types/proposal"
	"github.com/pactus-project/pactus/types/protocol"
	"github.com/pactus-project/pactus/types/validator"
	"github.com/pactus-project/pactus/util/testsuite"
	"github.com/stretchr/testify/require"
)

func TestM3F01FutureProposalUpdatesProtocolVersion(t *testing.T) {
	td := setup(t, nil)

	targetValidator := td.GenerateTestValidator()
	td.state.FakeCommittee.FakeValidators = []*validator.Validator{targetValidator}
	target := targetValidator.Address()
	height := td.state.LastBlockHeight() + 2

	// 提案由任意密钥签名，目标地址为委员会成员；当前高度之外不经过签名门控。
	blk, _ := td.GenerateTestBlock(height, testsuite.BlockWithProposer(target))
	prop := proposal.NewProposal(height, 0, blk)
	td.HelperSignProposal(td.RandValKey(), prop)

	msg := message.NewProposalMessage(prop)
	msg.ProtocolVersion = protocol.ProtocolVersionLatest

	called := false
	td.consV1Mgr.EXPECT().SetProposal(prop).Times(1)
	td.state.EXPECT().
		UpdateValidatorProtocolVersion(target, protocol.ProtocolVersionLatest).
		Do(func(_ crypto.Address, version protocol.Version) {
			called = version == protocol.ProtocolVersionLatest
		}).
		Times(1)

	td.receivingNewMessage(td.sync, msg, td.RandPeerID())
	require.True(t, called)
}
