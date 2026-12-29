'use client';

import React, { useEffect, useState } from 'react';

interface Lead {
  id: string;
  tenant_id: string;
  phone: string;
  status: string;
  score: number;
  name?: string;
  created_at: string;
}

interface Analytics {
  missed_calls: number;
  hot_leads: number;
  total_leads: number;
}

export default function OperatorDashboard() {
  const [leads, setLeads] = useState<Lead[]>([]);
  const [analytics, setAnalytics] = useState<Analytics>({ missed_calls: 0, hot_leads: 0, total_leads: 0 });
  const [loading, setLoading] = useState(true);
  const [tenantId, setTenantId] = useState('default-tenant');

  const fetchData = async () => {
    try {
      const res = await fetch(`/api/operator/leads?tenant_id=${tenantId}`);
      const data = await res.json();
      if (data.leads) setLeads(data.leads);
      if (data.analytics) setAnalytics(data.analytics);
    } catch (err) {
      console.error('Failed to fetch dashboard data', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 10000);
    return () => clearInterval(interval);
  }, [tenantId]);

  const updateStatus = async (leadId: string, newStatus: string) => {
    try {
      await fetch(`/api/operator/leads/${leadId}/status`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ tenant_id: tenantId, status: newStatus }),
      });
      fetchData();
    } catch (err) {
      console.error('Failed to update lead status', err);
    }
  };

  if (loading) {
    return <div className="p-6 text-center text-gray-600">Loading Operator Dashboard...</div>;
  }

  return (
    <main className="min-h-screen bg-gray-50 p-4 max-w-md mx-auto font-sans">
      <header className="mb-6 flex justify-between items-center">
        <h1 className="text-xl font-bold text-gray-900">Clinic Operator</h1>
        <select 
          value={tenantId} 
          onChange={(e) => setTenantId(e.target.value)}
          className="border rounded p-1 text-sm bg-white text-gray-700"
        >
          <option value="default-tenant">Default Clinic</option>
          <option value="tenant-alpha">Alpha Clinic</option>
        </select>
      </header>

      <section className="grid grid-cols-2 gap-4 mb-6">
        <div className="bg-red-50 border border-red-200 p-4 rounded-lg shadow-sm">
          <div className="text-sm font-medium text-red-600">Missed Calls</div>
          <div className="text-2xl font-bold text-red-900 mt-1">{analytics.missed_calls}</div>
        </div>
        <div className="bg-amber-50 border border-amber-200 p-4 rounded-lg shadow-sm">
          <div className="text-sm font-medium text-amber-600">Hot Leads</div>
          <div className="text-2xl font-bold text-amber-900 mt-1">{analytics.hot_leads}</div>
        </div>
      </section>

      <section className="space-y-4">
        <h2 className="text-lg font-semibold text-gray-800">Recent Leads</h2>
        {leads.length === 0 ? (
          <p className="text-gray-500 text-sm">No leads found for this tenant.</p>
        ) : (
          leads.map((lead) => (
            <div key={lead.id} className="bg-white border rounded-lg p-4 shadow-sm space-y-3">
              <div className="flex justify-between items-start">
                <div>
                  <div className="font-medium text-gray-900">{lead.name || lead.phone}</div>
                  <div className="text-xs text-gray-500">Score: {lead.score} | Status: <span className="font-semibold text-gray-700">{lead.status}</span></div>
                </div>
                <div className="flex space-x-2">
                  <a 
                    href={`tel:${lead.phone}`}
                    className="bg-green-600 text-white px-3 py-1 rounded text-xs font-medium hover:bg-green-700"
                  >
                    Call
                  </a>
                  <a 
                    href={`https://wa.me/${lead.phone.replace(/\D/g, '')}`}
                    target="_blank"
                    rel="noreferrer"
                    className="bg-emerald-600 text-white px-3 py-1 rounded text-xs font-medium hover:bg-emerald-700"
                  >
                    WhatsApp
                  </a>
                </div>
              </div>
              <div className="flex space-x-2 pt-2 border-t text-xs">
                <button 
                  onClick={() => updateStatus(lead.id, 'contacted')}
                  className="bg-gray-100 hover:bg-gray-200 text-gray-800 px-2 py-1 rounded"
                >
                  Mark Contacted
                </button>
                <button 
                  onClick={() => updateStatus(lead.id, 'booked')}
                  className="bg-blue-50 hover:bg-blue-100 text-blue-800 px-2 py-1 rounded"
                >
                  Mark Booked
                </button>
              </div>
            </div>
          ))
        )}
      </section>
    </main>
  );
}
