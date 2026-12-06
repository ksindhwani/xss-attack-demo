import { createContext, useContext, useEffect, useState, useCallback } from 'react'
import { api } from './api'

// Reads the Vulnerable/Fixed switches from the backend so every page can
// decide, at render time, which code path to run for its attack.
const VulnFlagsContext = createContext({ flags: [], loading: true, isVulnerable: () => true, reload: () => {} })

export function VulnFlagsProvider({ children }) {
  const [flags, setFlags] = useState([])
  const [loading, setLoading] = useState(true)

  const reload = useCallback(async () => {
    try {
      const data = await api.vulnFlags()
      setFlags(data || [])
    } catch (e) {
      console.error('could not load vuln flags', e)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    reload()
  }, [reload])

  function isVulnerable(key) {
    const flag = flags.find((f) => f.key === key)
    // Fail open to "vulnerable" if the flag hasn't loaded yet or is unknown --
    // matches the backend's default-safe-side behaviour.
    return flag ? flag.enabled : true
  }

  return (
    <VulnFlagsContext.Provider value={{ flags, loading, isVulnerable, reload }}>
      {children}
    </VulnFlagsContext.Provider>
  )
}

export function useVulnFlags() {
  return useContext(VulnFlagsContext)
}
