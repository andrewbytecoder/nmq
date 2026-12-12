package etcd

import (
	"context"
	"errors"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type Client struct {
	c *clientv3.Client
}

func NewEtcdClient(endpoints []string) (*Client, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, errors.New("connect to etcd failed:" + err.Error())
	}
	return &Client{
		c: cli,
	}, nil
}

func (e *Client) Get(path string, timeout time.Duration) (*clientv3.GetResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	etcdResp, err := e.c.Get(ctx, path, clientv3.WithLimit(0))
	if err != nil {
		return nil, err
	}
	return etcdResp, nil
}

func (e *Client) GetByPrefix(path string, timeout time.Duration) (*clientv3.GetResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	etcdResp, err := e.c.Get(ctx, path, clientv3.WithPrefix(), clientv3.WithLimit(0))
	if err != nil {
		return nil, err
	}
	return etcdResp, nil
}

func (e *Client) Put(path string, value string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := e.c.Put(ctx, path, value)
	return err
}

func (e *Client) PutWithTTL(path string, value string, ttl int64, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	lease, err := e.c.Grant(ctx, ttl)
	if err != nil {
		return err
	}
	_, err = e.c.Put(ctx, path, value, clientv3.WithLease(lease.ID))
	return err
}
func (e *Client) Delete(path string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := e.c.Delete(ctx, path)
	return err
}

func (e *Client) DeleteByPrefix(path string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := e.c.Delete(ctx, path, clientv3.WithPrefix())
	return err
}

func (e *Client) Watch(path string, PutCallback func(key string, value string), DeleteCallback func(key string)) {
	// 创建一个Watcher
	watcher := clientv3.NewWatcher(e.c)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// 监听key的变化
	watchChan := watcher.Watch(ctx, path)
	// 循环监听变化
	for wResp := range watchChan {
		for _, event := range wResp.Events {
			switch event.Type {
			case clientv3.EventTypePut:
				if PutCallback != nil {
					// 键被创建或更新
					PutCallback(string(event.Kv.Key), string(event.Kv.Value))
				}
			case clientv3.EventTypeDelete: // 键被删除
				if DeleteCallback != nil {
					DeleteCallback(string(event.Kv.Key))
				}
			}
		}
	}
}

func (e *Client) WatchByPrefix(prefix string, PutCallback func(key string, value string), DeleteCallback func(key string)) *clientv3.WatchChan {
	// 创建一个Watcher
	watcher := clientv3.NewWatcher(e.c)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	watchChan := watcher.Watch(ctx, prefix, clientv3.WithPrefix())
	return &watchChan
}

func (e *Client) Close() {
	_ = e.c.Close()
}
