import { useVulnFlags } from '../../VulnFlagsContext'
import { api } from '../../api'

// This page IS the "Vulnerable / Fixed switch" from the training deck.
// Toggling a row writes to the backend's vuln_flags table; every page that
// cares about that attack re-reads it on next render.
export default function VulnFlagsPage() {
  const { flags, reload } = useVulnFlags()

  async function toggle(key, enabled) {
    await api.setVulnFlag(key, enabled)
    await reload()
  }

  const tiers = ['beginner', 'intermediate', 'advanced']

  return (
    <div className="container">
      <h1>Admin: Attack Lab</h1>
      <p className="muted">
        Enabled = the app runs the VULNERABLE code path. Disable a row once you've implemented its fix,
        then re-run the same exploit to show it fail.
      </p>
      {tiers.map((tier) => (
        <div className="card" key={tier}>
          <h3 style={{ textTransform: 'capitalize' }}>{tier}</h3>
          {flags.filter((f) => f.tier === tier).map((flag) => (
            <div className="flag-row" key={flag.key}>
              <div>
                <b>{flag.title}</b>
                <div className="muted">{flag.key}</div>
              </div>
              <div>
                <span className={`badge ${flag.enabled ? 'vuln' : 'fixed'}`}>
                  {flag.enabled ? 'Vulnerable' : 'Fixed'}
                </span>
                {' '}
                <button
                  className={flag.enabled ? 'danger' : 'secondary'}
                  onClick={() => toggle(flag.key, !flag.enabled)}
                >
                  Set to {flag.enabled ? 'Fixed' : 'Vulnerable'}
                </button>
              </div>
            </div>
          ))}
        </div>
      ))}
      <p className="muted">
        Self-XSS (#4), Universal XSS, Relative Path Overwrite, and UTF-7 XSS have no switch here --
        see docs/FIX-GUIDE.md for why.
      </p>
    </div>
  )
}
