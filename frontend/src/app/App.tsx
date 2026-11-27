import { BrowserRouter, useLocation } from 'react-router-dom'
import { AppRoutes } from './AppRoutes'
import { AppErrorBoundary } from './AppErrorBoundary'

function BoundaryRoot() {
  const location = useLocation()
  return (
    <AppErrorBoundary resetKey={location.pathname}>
      <AppRoutes />
    </AppErrorBoundary>
  )
}

export default function App() {
  return (
    <BrowserRouter>
      <BoundaryRoot />
    </BrowserRouter>
  )
}