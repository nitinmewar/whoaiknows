import { createContext, useContext } from 'react'
import type { Me } from './api'

// The signed-in account on the public pages, or null. The shell loads it once;
// the app has its own, stricter, loader in AppLayout.
export const SessionCtx = createContext<Me | null>(null)
export const useSession = () => useContext(SessionCtx)
