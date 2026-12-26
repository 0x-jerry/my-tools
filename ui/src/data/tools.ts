export interface ToolCardData {
  id: string
  name: string
  description: string
  glyph: string
  tags: readonly string[]
  to: string
}

export const tools: readonly ToolCardData[] = [
  {
    id: 'vocab',
    name: '生词本',
    description: '输入单词或生僻字，查询读音、释义和例句，确认后保存到本机。',
    glyph: 'Aa',
    tags: ['读音', '释义', '例句', '多字典'],
    to: '/vocab',
  },
]
