package components

import (
	"github.com/egoist/mygo/ui"

	chatbubble "my-tools/internal/components/chat_bubble"
	entry_row "my-tools/internal/components/entry_row"
	"my-tools/internal/components/list"
	listitem "my-tools/internal/components/list_item"
	"my-tools/internal/components/sidebar"
)

type SidebarProps = sidebar.SidebarProps
type NavItemProps = sidebar.NavItemProps

func Sidebar(p SidebarProps) ui.Element { return sidebar.Sidebar(p) }
func NavItem(p NavItemProps) ui.Element { return sidebar.NavItem(p) }

type ListProps[T any, K comparable] = list.ListProps[T, K]
type EntryRowProps = entry_row.EntryRowProps
type ListItemProps = listitem.Props

func List[T any, K comparable](p ListProps[T, K]) ui.Element { return list.List(p) }
func EntryRow(p EntryRowProps) ui.Element                    { return entry_row.EntryRow(p) }
func ListItem(p ListItemProps) ui.Element                    { return listitem.Item(p) }

type ChatBubbleRole = chatbubble.Role

type ChatBubbleProps = chatbubble.Props

const (
	ChatRoleUser      = chatbubble.RoleUser
	ChatRoleAssistant = chatbubble.RoleAssistant
)

func ChatBubble(p ChatBubbleProps) ui.Element { return chatbubble.Bubble(p) }
