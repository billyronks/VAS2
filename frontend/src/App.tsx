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

const mockMetrics: MetricSample[] = Array.from({ length: 10 }).map((_, idx) => ({
  timestamp: new Date(Date.now() - idx * 60000).toISOString(),
  tps: 80000 + idx * 1500,
  queueDepth: 500 + idx * 10,
  firewallBlocks: idx * 2
}))

const mockRules: Rule[] = [
  { id: 'default-allow', name: 'Allow All', action: 'allow', tenants: ['*'], protocols: ['HTTP', 'SMPP'] },
  { id: 'fraud-geo', name: 'Block Fraud Geo', action: 'block', tenants: ['tenant-a'], protocols: ['SMPP'] }
]

export function App() {
  const [metrics, setMetrics] = useState<MetricSample[]>(mockMetrics)
  const [rules, setRules] = useState<Rule[]>(mockRules)

  useEffect(() => {
    const timer = setInterval(() => {
      setMetrics(prev => [{
        timestamp: new Date().toISOString(),
        tps: 90000 + Math.random() * 5000,
        queueDepth: 400 + Math.random() * 100,
        firewallBlocks: Math.floor(Math.random() * 5)
      }, ...prev.slice(0, 9)])
    }, 5000)
    return () => clearInterval(timer)
  }, [])

  const latest = metrics[0]
  const totalBlocks = useMemo(() => metrics.reduce((acc, m) => acc + m.firewallBlocks, 0), [metrics])

  const onAddRule = () => {
    const newRule: Rule = {
      id: `rule-${rules.length + 1}`,
      name: `Rule ${rules.length + 1}`,
      action: 'flag',
      tenants: ['tenant-default'],
      protocols: ['HTTP']
    }
    setRules(prev => [newRule, ...prev])
  }

  return (
    <div className="layout">
      <header>
        <h1>SMSC Control Center</h1>
        <p>Real-time visibility across SMPP, SIGTRAN, HTTPS and USSD gateways.</p>
      </header>
      <section className="grid">
        <article>
          <h2>Instant Throughput</h2>
          <div className="metric">{latest.tps.toFixed(0)} TPS</div>
          <p>Queue depth: {latest.queueDepth.toFixed(0)}</p>
        </article>
        <article>
          <h2>Firewall Insights</h2>
          <div className="metric">{totalBlocks} blocked (5 min)</div>
          <button onClick={onAddRule}>Add Rule</button>
        </article>
        <article>
          <h2>Tenant Overview</h2>
          <p>Partners onboarded: 42</p>
          <p>Active services: 15</p>
        </article>
      </section>
      <section>
        <h2>Firewall Rules</h2>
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

