import MDEditor, { getCommands, getExtraCommands } from '@uiw/react-md-editor'
import '@uiw/react-md-editor/markdown-editor.css'
import '@uiw/react-markdown-preview/markdown.css'

const COMMANDS = getCommands()
const EXTRA_COMMANDS = getExtraCommands()

interface MarkdownEditorProps {
  value: string
  onChange: (value: string) => void
}

export function MarkdownEditor({ onChange, value }: MarkdownEditorProps) {
  return (
    <MDEditor
      value={value}
      onChange={(content) => onChange(content ?? '')}
      preview={
        window.matchMedia?.('(max-width: 779px)').matches ? 'edit' : 'live'
      }
      height={Math.min(480, Math.max(280, window.innerHeight - 340))}
      minHeight={320}
      maxHeight={720}
      visibleDragbar
      commands={COMMANDS}
      extraCommands={EXTRA_COMMANDS}
      textareaProps={{
        placeholder: '# 今天的收获\n\n用 Markdown 写下关键概念、疑问和下一步。',
      }}
      data-color-mode="light"
    />
  )
}
