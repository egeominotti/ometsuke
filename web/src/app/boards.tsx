import type { RouteObject } from 'react-router'
import { Sidebar } from './shell/Sidebar'
import { Topbar } from './shell/Topbar'

/** The two shell components alone, for the identity check; the fixtures build only. */
export const boardRoutes: RouteObject[] = [
  { path: '/__board/topbar', element: <Topbar /> },
  { path: '/__board/sidebar', element: <Sidebar active="overview" /> },
]
