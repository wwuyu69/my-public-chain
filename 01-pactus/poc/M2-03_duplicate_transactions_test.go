package message

// 发现编号：M2-03（High）
// 漏洞点：TransactionsMessage.BasicCheck 没有交易数量上限或 ID 去重，同一笔有效签名交易
//         解码成 1000 个独立对象后全部通过检查，每个副本都会独立执行签名验证。
// 复现前提：Pactus 基线源码；本文件位于 sync/bundle/message 包；消息总大小不超过 1 MiB。
// 运行方式：将本文件复制到 Pactus 源码的 sync/bundle/message/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3M2_03DuplicateTransactionsPassBasicCheck$' -count=1 -timeout 120s -v ./sync/bundle/message
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过；单副本基准与长期吞吐不在本测试范围。

import (
	"testing"

	"github.com/pactus-project/pactus/types/tx"
	"github.com/pactus-project/pactus/util/testsuite"
	"github.com/stretchr/testify/require"
)

const m3DuplicateTransactionCount = 1000

func TestM3M2_03DuplicateTransactionsPassBasicCheck(t *testing.T) {
	ts := testsuite.NewTestSuite(t)

	// GenerateTestTransferTx 已经带有符合 BasicCheck 的签名。
	original := ts.GenerateTestTransferTx()
	raw, err := original.Bytes()
	require.NoError(t, err)

	transactions := make([]*tx.Tx, 0, m3DuplicateTransactionCount)
	for i := 0; i < m3DuplicateTransactionCount; i++ {
		trx, err := tx.FromBytes(raw)
		require.NoError(t, err)
		transactions = append(transactions, trx)
	}

	msg := NewTransactionsMessage(transactions)
	require.NoError(t, msg.BasicCheck())
}
