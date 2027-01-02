package controller

import "my-tools/tools_kit/downloader"

func (c *Controller) Downloader() *downloader.Manager {
	if c.adapter == nil {
		return nil
	}
	provider, ok := c.adapter.(interface{ Downloader() *downloader.Manager })
	if !ok {
		return nil
	}
	return provider.Downloader()
}
