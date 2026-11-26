import { createContext, useContext, useEffect, useState, type ReactNode, type Dispatch, type SetStateAction } from 'react'

interface Selection { alert_id?: string; entry_id?: string; signal_id?: string; graph_name?: string; graph_step?: string; usage_from?: string; usage_to?: string }
const Selected = createContext<Selection>({})
const Update = createContext<Dispatch<SetStateAction<Selection>> | undefined>(undefined)

export function HelpSelectionProvider({ children }: { children: ReactNode }) {
  const [selection, set] = useState<Selection>({})
  return <Update.Provider value={set}><Selected.Provider value={selection}>{children}</Selected.Provider></Update.Provider>
}

/** Publish only record identifiers already selected on the page. Editable form data has no place in this context. */
export function useHelpSelection({ alert_id, entry_id, signal_id, graph_name, graph_step, usage_from, usage_to }: Selection) {
  const update = useContext(Update)
  useEffect(() => {
    update?.({ alert_id, entry_id, signal_id, graph_name, graph_step, usage_from, usage_to })
    return () => update?.({})
  }, [update, alert_id, entry_id, signal_id, graph_name, graph_step, usage_from, usage_to])
}

export function useSelectedHelpRecords() {
  return useContext(Selected)
}
