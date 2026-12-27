package icons

import "github.com/egoist/mygo/ui"

var Grid = strokeIcon(`<rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/>`)

func GridIcon() *ui.SVG { return Grid }
