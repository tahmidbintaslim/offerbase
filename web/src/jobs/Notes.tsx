import { useEffect, useRef, useState } from "react";
import Placeholder from "@tiptap/extension-placeholder";
import TaskItem from "@tiptap/extension-task-item";
import TaskList from "@tiptap/extension-task-list";
import { EditorContent, useEditor, type JSONContent } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import { Bold, Heading2, Italic, List, ListChecks, ListOrdered, Quote } from "lucide-react";
import { cn } from "../lib/cn";

/** Block notes editor. Saves itself shortly after you stop typing. */
export function Notes({ initial, onSave }: { initial: JSONContent | undefined; onSave(doc: JSONContent): Promise<unknown> }) {
  const [state, setState] = useState<"idle" | "saving" | "saved" | "error">("idle");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const editor = useEditor({
    injectCSS: false, // our CSP forbids injected <style>; styles are in app.css
    extensions: [StarterKit, TaskList, TaskItem.configure({ nested: true }), Placeholder.configure({ placeholder: "Notes, questions to ask, people you spoke to…" })],
    content: initial && initial.type ? initial : undefined,
    editorProps: { attributes: { "aria-label": "Notes", role: "textbox", "aria-multiline": "true" } },
    onUpdate: ({ editor }) => {
      clearTimeout(timer.current);
      setState("saving");
      timer.current = setTimeout(() => onSave(editor.getJSON()).then(() => setState("saved"), () => setState("error")), 700);
    },
  });
  useEffect(() => () => clearTimeout(timer.current), []);
  if (!editor) return null;

  const tools = [
    ["Bold", Bold, () => editor.chain().focus().toggleBold().run(), editor.isActive("bold")],
    ["Italic", Italic, () => editor.chain().focus().toggleItalic().run(), editor.isActive("italic")],
    ["Heading", Heading2, () => editor.chain().focus().toggleHeading({ level: 2 }).run(), editor.isActive("heading", { level: 2 })],
    ["Bullet list", List, () => editor.chain().focus().toggleBulletList().run(), editor.isActive("bulletList")],
    ["Numbered list", ListOrdered, () => editor.chain().focus().toggleOrderedList().run(), editor.isActive("orderedList")],
    ["Checklist", ListChecks, () => editor.chain().focus().toggleTaskList().run(), editor.isActive("taskList")],
    ["Quote", Quote, () => editor.chain().focus().toggleBlockquote().run(), editor.isActive("blockquote")],
  ] as const;

  return (
    <div className="notes">
      <div role="toolbar" aria-label="Formatting" className="mb-3 flex flex-wrap items-center gap-1 border-b border-line pb-3">
        {tools.map(([label, Icon, run, active]) => (
          <button key={label} type="button" aria-label={label} title={label} aria-pressed={active} onClick={run} className={cn("inline-flex size-9 items-center justify-center rounded-lg text-muted hover:bg-sunk hover:text-ink", active && "bg-brand-soft text-brand-text")}>
            <Icon size={17} aria-hidden="true" />
          </button>
        ))}
        <span role="status" className={cn("ml-auto text-xs", state === "error" ? "text-danger" : "text-muted")}>
          {state === "saving" ? "Saving…" : state === "saved" ? "Saved" : state === "error" ? "Couldn't save. Keep this tab open and try again." : ""}
        </span>
      </div>
      <EditorContent editor={editor} />
    </div>
  );
}
