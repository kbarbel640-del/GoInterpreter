import { Routes, Route } from 'react-router'
import Layout from '@/components/Layout'
import Dashboard from '@/pages/Dashboard'
import ProviderPage from '@/pages/ProviderPage'
import SessionsPage from '@/pages/SessionsPage'
import DecisionsPage from '@/pages/DecisionsPage'
import LearningsPage from '@/pages/LearningsPage'
import MacrosPage from '@/pages/MacrosPage'
import SearchPage from '@/pages/SearchPage'
import SettingsPage from '@/pages/SettingsPage'

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route path="/" element={<Dashboard />} />
        <Route path="/providers" element={<ProviderPage />} />
        <Route path="/sessions" element={<SessionsPage />} />
        <Route path="/decisions" element={<DecisionsPage />} />
        <Route path="/learnings" element={<LearningsPage />} />
        <Route path="/macros" element={<MacrosPage />} />
        <Route path="/search" element={<SearchPage />} />
        <Route path="/settings" element={<SettingsPage />} />
      </Route>
    </Routes>
  )
}
