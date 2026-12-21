package sync

// 发现编号：M2-01（High）
// 漏洞点：BlocksResponse 未绑定下载会话，结构可解码但未通过 BasicCheck 的区块可写入同步缓存；
//         按 H+1、H、H 顺序注入后，H 与 H+1 被伪区块占位，合法公告在缓存处被忽略。
// 复现前提：Pactus 基线源码；本文件位于 sync 包；用包装状态让 CommitBlock 返回错误以模拟假证书校验失败。
// 运行方式：将本文件复制到 Pactus 源码的 sync/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3M2_01BlocksResponseCachePoison$' -count=1 -timeout 60s -v ./sync
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过。

import (
	"errors"
	"testing"

	"github.com/pactus-project/pactus/state"
	"github.com/pactus-project/pactus/sync/bundle/message"
	"github.com/pactus-project/pactus/types/block"
	"github.com/pactus-project/pactus/types/certificate"
	"github.com/stretchr/testify/require"
)

var errM3RejectCommit = errors.New("m3: reject commit")

// 只拦截 CommitBlock，让高度 H 的假证书失败后保持 state 高度不变。
type m3RejectCommitState struct {
	*state.FakeState
}

func (*m3RejectCommitState) CommitBlock(*block.Block, *certificate.Certificate) error {
	return errM3RejectCommit
}

func TestM3M2_01BlocksResponseCachePoison(t *testing.T) {
	td := setup(t, nil)
	td.sync.state = &m3RejectCommitState{FakeState: td.state}

	initialHeight := td.state.FakeHeight
	height := initialHeight + 1
	fakeH, _ := td.GenerateTestBlock(height)
	fakeH1, _ := td.GenerateTestBlock(height + 1)

	peerID := td.RandPeerID()

	sendResponse := func(blk *block.Block) {
		data, err := blk.Bytes()
		require.NoError(t, err)

		msg := message.NewBlocksResponseMessage(
			message.ResponseCodeMoreBlocks,
			"m3-more-blocks",
			1,
			height,
			[][]byte{data},
			nil,
		)
		td.receivingNewMessage(td.sync, msg, peerID)
	}

	// 第一步：写入 H+1；其 PrevCertificate 会在缓存 H 写入假证书 H。
	sendResponse(fakeH1)
	require.Nil(t, td.sync.cache.GetBlock(height))
	require.NotNil(t, td.sync.cache.GetCertificate(height))

	// 第二步：写入 H；CommitBlock 失败，清理 H 区块和 H 证书。
	sendResponse(fakeH)
	require.Nil(t, td.sync.cache.GetBlock(height))
	require.Nil(t, td.sync.cache.GetCertificate(height))

	// 第三步：再次写入 H，此时 H 无证书，H+1 伪区块仍占位。
	sendResponse(fakeH)
	require.NotNil(t, td.sync.cache.GetBlock(height))
	require.NotNil(t, td.sync.cache.GetBlock(height + 1))
	require.Nil(t, td.sync.cache.GetCertificate(height))

	// 合法 H 公告会在 handler_block_announce.go 的缓存提前返回处被忽略。
	honestH, honestCertH := td.GenerateTestBlock(height)
	td.receivingNewMessage(
		td.sync,
		message.NewBlockAnnounceMessage(honestH, honestCertH, nil),
		td.RandPeerID(),
	)
	require.Equal(t, fakeH.Hash(), td.sync.cache.GetBlock(height).Hash())

	// H+1 公告同样在缓存处返回，其 PrevCertificate 不会为 H 补证书。
	honestH1, honestCertH1 := td.GenerateTestBlock(height + 1)
	td.receivingNewMessage(
		td.sync,
		message.NewBlockAnnounceMessage(honestH1, honestCertH1, nil),
		td.RandPeerID(),
	)
	require.Equal(t, fakeH1.Hash(), td.sync.cache.GetBlock(height+1).Hash())
	require.Equal(t, initialHeight, td.state.FakeHeight, "提交失败不应推进测试状态")
}
