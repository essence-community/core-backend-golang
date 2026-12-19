package cluster

import (
	"io"

	"ungate/cluster/clusterv1"
)

// Push исполняет команду соседа и отвечает Pong после исполнения.
func (n *Node) Push(stream clusterv1.Cluster_PushServer) error {
	n.notePeer(peerName(stream.Context()))
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		pong := &clusterv1.PongResponse{RequestId: req.GetRequestId(), Status: clusterv1.Status_Success}
		if n.handle == nil {
			pong.Status = clusterv1.Status_Error
			pong.Error = "unknown command " + req.GetQuery()
		} else if data, err := n.handle(req.GetQuery(), req.GetData()); err != nil {
			pong.Status = clusterv1.Status_Error
			pong.Error = err.Error()
		} else {
			pong.Data = data
		}
		if err := stream.Send(pong); err != nil {
			return err
		}
	}
}

// Pull отдаёт ожидающую команду соседу. Пустая очередь поток не закрывает.
func (n *Node) Pull(stream clusterv1.Cluster_PullServer) error {
	peer := peerName(stream.Context())
	n.notePeer(peer)
	ch := n.queue(peer)
	for {
		if _, err := stream.Recv(); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case <-n.ctx.Done():
			return n.ctx.Err()
		case item := <-ch:
			resp := &clusterv1.NotifyResponse{
				Status:    clusterv1.Status_Success,
				Query:     item.query,
				RequestId: item.id,
				Data:      item.data,
			}
			if err := stream.Send(resp); err != nil {
				return err
			}
		}
	}
}
