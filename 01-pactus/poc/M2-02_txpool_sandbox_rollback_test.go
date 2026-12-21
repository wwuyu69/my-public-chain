package txpool

// 发现编号：M2-02（Medium）
// 漏洞点：交易池在 Check 失败后未回滚共享 sandbox，失败的 bond 留下 validator，
//         使后续同一公钥的正常 bond 触发 ErrPublicKeyAlreadySet；重置 sandbox 后恢复正常。
// 复现前提：Pactus 基线源码；本文件位于 txpool 包；使用该包现有 setupRealExecution 与真实 sandbox。
// 运行方式：将本文件复制到 Pactus 源码的 txpool/ 目录，在源码根目录执行
//           go test -mod=readonly -run '^TestM3M2_02FailedBondPollutesTxPoolSandbox$' -count=1 -timeout 60s -v ./txpool
// 验证状态：2026-12-21 在 Go 1.27.5（windows/amd64）下通过。

import (
	"testing"

	"github.com/pactus-project/pactus/execution/executor"
	"github.com/pactus-project/pactus/types/tx"
	"github.com/stretchr/testify/require"
)

func TestM3M2_02FailedBondPollutesTxPoolSandbox(t *testing.T) {
	data := setupRealExecution(t)

	sender, senderKey := data.addAccount(100e9)
	validatorPub, _ := data.RandBLSKeyPair()
	validatorAddr := validatorPub.ValidatorAddress()
	lockTime := data.pool.sbx.CurrentHeight()
	fee := data.pool.fixedFee()

	// 结构有效、签名有效，但 stake=0，Check 失败；MakeNewValidator 已经写入 sandbox。
	badBond := tx.NewBondTx(lockTime, sender, validatorAddr, validatorPub, 0, 0)
	data.HelperSignTransaction(senderKey, badBond)
	require.Error(t, data.pool.AppendTx(badBond))
	require.NotNil(t, data.pool.sbx.Validator(validatorAddr))

	// 同一公钥的正常首笔 bond 被失败的 sandbox 对象挡住。
	goodBond := tx.NewBondTx(lockTime, sender, validatorAddr, validatorPub, 50e9, fee)
	data.HelperSignTransaction(senderKey, goodBond)
	require.ErrorIs(t, data.pool.AppendTx(goodBond), executor.ErrPublicKeyAlreadySet)

	// 对照：换一个干净 sandbox，同一正常 bond 可以进入。
	data.pool.SetNewSandboxAndRecheck(data.newSandbox())
	require.NoError(t, data.pool.AppendTx(goodBond))
}
