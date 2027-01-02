package controller

import "my-tools/tools_kit/downloader"

func (c *Controller) Downloader() *downloader.Manager {
	if c.backend == nil {
		return nil
	}
	provider, ok := c.backend.(interface{ Downloader() *downloader.Manager })
	if !ok {
		return nil
	}
	return provider.Downloader()
}
