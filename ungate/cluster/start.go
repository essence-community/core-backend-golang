package cluster

import (
	"share"

	"go.uber.org/zap"
)

// StartProcess поднимает кластер из конфига процесса. cluster.enable false или неполный конфиг не стартует.
func StartProcess() *Node {
	cfg := FromShare(share.GetConfig())
	cfg.Handle = Execute
	node, err := Start(cfg)
	if err != nil {
		zap.L().Error("cluster start", zap.Error(err))
		return nil
	}
	Bind(node)
	return node
}
