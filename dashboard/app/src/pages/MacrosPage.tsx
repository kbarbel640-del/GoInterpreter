import { useEffect, useState } from 'react'
import { Zap, Plus, X } from 'lucide-react'
import MacroCard from '@/components/MacroCard'
import { getMacros, createMacro } from '@/lib/api'
import { macros as initialMacros } from '@/lib/mockData'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import type { Macro } from '@/types'

export default function MacrosPage() {
  const [macros, setMacros] = useState<Macro[]>(initialMacros)
  const [editingMacro, setEditingMacro] = useState<Macro | null>(null)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [commands, setCommands] = useState<string[]>([''])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    getMacros()
      .then((data) => {
        if (!cancelled && data.macros.length > 0) {
          setMacros(data.macros)
        }
      })
      .catch((err) => console.error('Failed to load macros:', err))
      .finally(() => { if (!cancelled) setLoading(false) })
    return () => { cancelled = true }
  }, [])

  const resetForm = () => {
    setName('')
    setDescription('')
    setCommands([''])
    setEditingMacro(null)
  }

  const openNew = () => {
    resetForm()
    setDialogOpen(true)
  }

  const openEdit = (macro: Macro) => {
    setEditingMacro(macro)
    setName(macro.name)
    setDescription(macro.description)
    setCommands([...macro.commands])
    setDialogOpen(true)
  }

  const handleSave = async () => {
    if (!name.trim() || commands.filter((c) => c.trim()).length === 0) return

    const filteredCommands = commands.filter((c) => c.trim())

    if (editingMacro) {
      setMacros((prev) =>
        prev.map((m) =>
          m.id === editingMacro.id
            ? { ...m, name, description, commands: filteredCommands }
            : m
        )
      )
    } else {
      try {
        const created = await createMacro({
          name,
          description,
          commands: filteredCommands,
          trigger: '',
        })
        setMacros((prev) => [created, ...prev])
      } catch (err) {
        console.error('Failed to create macro:', err)
        const newMacro: Macro = {
          id: `m${Date.now()}`,
          name,
          description,
          commands: filteredCommands,
          usage: 0,
          lastUsed: new Date().toISOString(),
          createdAt: new Date().toISOString(),
        }
        setMacros((prev) => [...prev, newMacro])
      }
    }

    setDialogOpen(false)
    resetForm()
  }

  const handleDelete = (id: string) => {
    setMacros((prev) => prev.filter((m) => m.id !== id))
  }

  const addCommandField = () => setCommands((prev) => [...prev, ''])
  const removeCommandField = (idx: number) => setCommands((prev) => prev.filter((_, i) => i !== idx))
  const updateCommand = (idx: number, value: string) =>
    setCommands((prev) => prev.map((c, i) => (i === idx ? value : c)))

  if (loading) {
    return (
      <div className="flex h-64 items-center justify-center text-sm text-gText-muted">
        Loading macros...
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-semibold text-gText-primary">Macros</h1>
          <p className="text-sm text-gText-muted mt-1">Create and manage command macros</p>
        </div>
        <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
          <DialogTrigger asChild>
            <Button
              onClick={openNew}
              className="flex items-center gap-2 bg-gAccent-cyan text-gBg-primary hover:bg-gAccent-cyan/90"
              size="sm"
            >
              <Plus size={14} />
              New Macro
            </Button>
          </DialogTrigger>
          <DialogContent className="border-gBorder bg-gBg-surface text-gText-primary">
            <DialogHeader>
              <DialogTitle className="text-gText-primary">
                {editingMacro ? 'Edit Macro' : 'New Macro'}
              </DialogTitle>
            </DialogHeader>
            <div className="space-y-4 pt-4">
              <div>
                <Label className="text-xs text-gText-muted">Name</Label>
                <Input
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="Macro name"
                  className="mt-1 border-gBorder bg-gBg-elevated text-gText-primary placeholder:text-gText-muted"
                />
              </div>
              <div>
                <Label className="text-xs text-gText-muted">Description</Label>
                <Input
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="What does this macro do?"
                  className="mt-1 border-gBorder bg-gBg-elevated text-gText-primary placeholder:text-gText-muted"
                />
              </div>
              <div>
                <Label className="text-xs text-gText-muted">Commands</Label>
                <div className="mt-1 space-y-2">
                  {commands.map((cmd, idx) => (
                    <div key={idx} className="flex items-center gap-2">
                      <Input
                        value={cmd}
                        onChange={(e) => updateCommand(idx, e.target.value)}
                        placeholder="Enter command"
                        className="border-gBorder bg-gBg-elevated text-gText-primary placeholder:text-gText-muted"
                      />
                      {commands.length > 1 && (
                        <button
                          onClick={() => removeCommandField(idx)}
                          className="rounded p-1.5 text-gText-muted hover:bg-gAccent-red/10 hover:text-gAccent-red transition-colors"
                        >
                          <X size={14} />
                        </button>
                      )}
                    </div>
                  ))}
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={addCommandField}
                  className="mt-2 border-gBorder text-gText-muted hover:bg-gBg-elevated hover:text-gText-primary"
                >
                  <Plus size={12} className="mr-1" />
                  Add Command
                </Button>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <Button
                  variant="outline"
                  onClick={() => { setDialogOpen(false); resetForm() }}
                  className="border-gBorder text-gText-muted hover:bg-gBg-elevated"
                  size="sm"
                >
                  Cancel
                </Button>
                <Button
                  onClick={handleSave}
                  className="bg-gAccent-cyan text-gBg-primary hover:bg-gAccent-cyan/90"
                  size="sm"
                >
                  {editingMacro ? 'Update' : 'Create'}
                </Button>
              </div>
            </div>
          </DialogContent>
        </Dialog>
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        {macros.map((macro) => (
          <MacroCard
            key={macro.id}
            macro={macro}
            onEdit={openEdit}
            onDelete={handleDelete}
          />
        ))}
      </div>

      {macros.length === 0 && (
        <div className="rounded-xl border border-gBorder bg-gBg-surface p-8 text-center">
          <Zap size={24} className="mx-auto text-gText-muted mb-2" />
          <p className="text-sm text-gText-muted">No macros yet. Create your first one!</p>
        </div>
      )}
    </div>
  )
}
