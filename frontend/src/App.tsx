import { useEffect, useMemo, useState } from 'react'
import './styles.css'

interface MetricSample {
  timestamp: string
  tps: number
  queueDepth: number
  firewallBlocks: number
}

interface Rule {
  id: string
  name: string
  action: string
  tenants: string[]
  protocols: string[]
}

interface VoiceSnapshot {
  cdrPerMinute: number
  geoRedundancy: string
}

const mockMetrics: MetricSample[] = Array.from({ length: 10 }).map((_, idx) => ({
  timestamp: new Date(Date.now() - idx * 60000).toISOString(),
  tps: 100000 - idx * 1200,
  queueDepth: 400 + idx * 15,
  firewallBlocks: idx * 3,
}))

const mockRules: Rule[] = [
  { id: 'omni-allow', name: 'Allow Tier-1 Campaigns', action: 'allow', tenants: ['orange', 'china-telecom'], protocols: ['SMPP', 'XMPP', 'WHATSAPP'] },
  { id: 'rcs-fraud', name: 'Block Fraudulent RCS', action: 'block', tenants: ['global-mno'], protocols: ['RCS'] },
]

const voiceSnapshot: VoiceSnapshot = {
  cdrPerMinute: 200000,
  geoRedundancy: 'Active-Active',
}

export function App() {
  const [metrics, setMetrics] = useState<MetricSample[]>(mockMetrics)
  const [rules, setRules] = useState<Rule[]>(mockRules)

  useEffect(() => {
    const timer = setInterval(() => {
      setMetrics(prev => [{
        timestamp: new Date().toISOString(),
        tps: 98000 + Math.random() * 4000,
        queueDepth: 350 + Math.random() * 80,
        firewallBlocks: Math.floor(Math.random() * 6),
      }, ...prev.slice(0, 9)])
    }, 5000)
    return () => clearInterval(timer)
  }, [])

  const latest = metrics[0]
  const totalBlocks = useMemo(() => metrics.reduce((acc, m) => acc + m.firewallBlocks, 0), [metrics])

  const onAddRule = () => {
    const newRule: Rule = {
      id: `rule-${rules.length + 1}`,
      name: `Flex Tier Guard ${rules.length + 1}`,
      action: 'flag',
      tenants: ['white-label-tenant'],
      protocols: ['WHATSAPP', 'INSTAGRAM'],
    }
    setRules(prev => [newRule, ...prev])
  }

  return (
    <div className="layout">
      <header>
        <h1>Alaris Labs UCaaS Command Center</h1>
        <p>Observability across inVoice CDR flows and the omnichannel messaging fabric (SMPP, XMPP, WhatsApp, Instagram, Telegram, Messenger, Viber, RCS).</p>
      </header>
      <section className="grid">
        <article>
          <h2>Messaging Throughput</h2>
          <div className="metric">{latest.tps.toFixed(0)} TPS</div>
          <p>Queue depth: {latest.queueDepth.toFixed(0)}</p>
        </article>
        <article>
          <h2>Voice & Flexibility</h2>
          <div className="metric">{voiceSnapshot.cdrPerMinute.toLocaleString()} CDR/min</div>
          <p>Geo redundancy: {voiceSnapshot.geoRedundancy}</p>
          <p>Flex modes: SaaS / On-Prem · License / MRC / Installment</p>
        </article>
        <article>
          <h2>Firewall Insights</h2>
          <div className="metric">{totalBlocks} actions (5 min)</div>
          <button onClick={onAddRule}>Author Flex Guard</button>
        </article>
      </section>
      <section>
        <h2>Policy Catalogue</h2>
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Name</th>
              <th>Action</th>
              <th>Tenants</th>
              <th>Protocols</th>
            </tr>
          </thead>
          <tbody>
            {rules.map(rule => (
              <tr key={rule.id}>
                <td>{rule.id}</td>
                <td>{rule.name}</td>
                <td>{rule.action}</td>
                <td>{rule.tenants.join(', ')}</td>
                <td>{rule.protocols.join(', ')}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </div>
  )
}
