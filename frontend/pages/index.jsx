import React, { useEffect, useState, useCallback } from 'react';

const ArchetypeIDE = () => {
  const [protocols, setProtocols] = useState([]);
  const [selectedProtocolId, setSelectedProtocolId] = useState(null);
  const [validationResults, setValidationResults] = useState(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState(null);
  const [activeTab, setActiveTab] = useState('graph');
  const [selectedObject, setSelectedObject] = useState(null);

  useEffect(() => {
    fetch('/api/state')
      .then(res => res.json())
      .then(data => setProtocols(data.protocols || []))
      .catch(err => setError(err.message));
  }, []);

  const handleValidate = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const url = selectedProtocolId 
        ? `/api/protocol/validate?protocol_id=${selectedProtocolId}`
        : '/api/protocol/validate';
      const res = await fetch(url);
      const data = await res.json();
      setValidationResults(data);
    } catch (err) {
      setError(err.message);
    } finally {
      setIsLoading(false);
    }
  }, [selectedProtocolId]);

  const selectedProtocol = protocols.find(p => p.id === selectedProtocolId);

  const getValidationCounts = () => {
    if (!validationResults) return { errors: 0, warnings: 0 };
    const protocolId = Object.keys(validationResults)[0];
    const result = validationResults[protocolId];
    return {
      errors: result.errors?.length || 0,
      warnings: result.warnings?.length || 0,
    };
  };

  const counts = getValidationCounts();

  return (
    <div className="min-h-screen bg-slate-900 text-slate-200 font-sans">
      <header className="border-b border-slate-700 bg-slate-800/50">
        <div className="px-4 py-3 flex items-center justify-between">
          <div className="flex items-center space-x-4">
            <h1 className="text-xl font-bold tracking-tight text-white">Archetype</h1>
            <span className="text-xs text-slate-400 font-mono bg-slate-700 px-2 py-0.5 rounded">v1.0.0-alpha</span>
            {selectedProtocol && (
              <div className="flex items-center space-x-2 ml-4">
                <span className="text-sm text-slate-400">|</span>
                <span className="text-sm font-mono text-blue-400">{selectedProtocol.name}</span>
                {counts.errors > 0 ? (
                  <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-900/50 text-red-400 border border-red-700">{counts.errors} Errors</span>
                ) : counts.warnings > 0 ? (
                  <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-amber-900/50 text-amber-400 border border-amber-700">{counts.warnings} Warnings</span>
                ) : (
                  <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-emerald-900/50 text-emerald-400 border border-emerald-700">Valid</span>
                )}
              </div>
            )}
          </div>
          <button onClick={handleValidate} disabled={isLoading} className="px-4 py-1.5 bg-blue-600 hover:bg-blue-700 disabled:bg-slate-600 text-white text-sm font-medium rounded transition-colors">
            {isLoading ? 'Validating...' : 'Validate Protocol'}
          </button>
        </div>
        <div className="px-4 flex items-center space-x-1 border-t border-slate-700">
          {['graph', 'grid', 'timeline'].map((tab) => (
            <button key={tab} onClick={() => setActiveTab(tab)} className={`px-4 py-2 text-sm font-medium border-b-2 transition-colors ${activeTab === tab ? 'border-blue-500 text-blue-400' : 'border-transparent text-slate-400 hover:text-slate-300'}`}>
              {tab.charAt(0).toUpperCase() + tab.slice(1)} View
            </button>
          ))}
        </div>
      </header>
      <main className="grid grid-cols-12 gap-0 h-[calc(100vh-120px)]">
        <aside className="col-span-2 border-r border-slate-700 bg-slate-800/30 overflow-y-auto">
          <div className="p-3 border-b border-slate-700"><h2 className="text-xs font-semibold text-slate-400 uppercase tracking-wider">Protocol Objects</h2></div>
          <div className="py-2">
            {selectedProtocol ? (
              [...(selectedProtocol.cohorts || []).map(c => ({...c, type: 'cohort'})), ...(selectedProtocol.endpoints || []).map(e => ({...e, type: 'endpoint'})), ...(selectedProtocol.visits || []).map(v => ({...v, type: 'visit'})), ...(selectedProtocol.assessments || []).map(a => ({...a, type: 'assessment'}))].map((item, idx) => (
                <div key={idx} className={`flex items-center py-1.5 px-2 cursor-pointer rounded transition-colors ${selectedObject?.id === item.id ? 'bg-blue-900/50 border-l-2 border-blue-500' : 'hover:bg-slate-700/50'}`} onClick={() => setSelectedObject(item)}>
                  <span className="mr-2 text-sm">{item.type === 'cohort' ? '👥' : item.type === 'endpoint' ? '🎯' : item.type === 'visit' ? '📅' : '🔬'}</span>
                  <span className="text-sm font-mono text-slate-300 truncate">{item.name}</span>
                </div>
              ))
            ) : (<div className="p-4 text-sm text-slate-500 italic">Select a protocol to view objects</div>)}
          </div>
        </aside>
        <section className="col-span-7 bg-slate-900 overflow-y-auto">
          {activeTab === 'graph' && (
            <div className="p-6">
              <h2 className="text-lg font-semibold mb-4 text-slate-300">Relational Protocol Graph</h2>
              {selectedProtocol ? (
                <div className="bg-slate-800 rounded-lg border border-slate-700 p-8 min-h-[400px] flex items-center justify-center">
                  <div className="text-center">
                    <div className="text-6xl mb-4">🕸️</div>
                    <p className="text-slate-400 mb-2">Interactive Node Graph</p>
                    <div className="mt-6 grid grid-cols-2 gap-4 text-left">
                      <div className="text-xs text-slate-500"><span className="text-blue-400 font-mono">Cohorts:</span> {selectedProtocol.cohorts?.length || 0}</div>
                      <div className="text-xs text-slate-500"><span className="text-purple-400 font-mono">Endpoints:</span> {selectedProtocol.endpoints?.length || 0}</div>
                      <div className="text-xs text-slate-500"><span className="text-green-400 font-mono">Visits:</span> {selectedProtocol.visits?.length || 0}</div>
                      <div className="text-xs text-slate-500"><span className="text-amber-400 font-mono">Assessments:</span> {selectedProtocol.assessments?.length || 0}</div>
                    </div>
                  </div>
                </div>
              ) : (<div className="bg-slate-800 rounded-lg border border-slate-700 p-8 min-h-[400px] flex items-center justify-center"><p className="text-sm italic text-slate-500">Select a protocol from the list to begin</p></div>)}
            </div>
          )}
          {activeTab === 'grid' && (
            <div className="p-6">
              <h2 className="text-lg font-semibold mb-4 text-slate-300">Schedule of Activities Matrix</h2>
              <div className="bg-slate-800 rounded-lg border border-slate-700 overflow-hidden">
                <table className="w-full text-sm">
                  <thead className="bg-slate-700"><tr><th className="px-4 py-3 text-left text-xs font-medium text-slate-300 uppercase">Assessment</th>{selectedProtocol?.visits?.map((visit, idx) => (<th key={idx} className="px-4 py-3 text-center text-xs font-medium text-slate-300 uppercase">{visit.name}<br/><span className="text-slate-500 font-normal">Day {visit.day}</span></th>))}</tr></thead>
                  <tbody className="divide-y divide-slate-700">{selectedProtocol?.assessments?.map((assessment, idx) => (<tr key={idx} className="hover:bg-slate-700/30"><td className="px-4 py-3 text-slate-300 font-mono text-xs">{assessment.name}</td>{selectedProtocol?.visits?.map((_, vIdx) => (<td key={vIdx} className="px-4 py-3 text-center"><div className="w-4 h-4 mx-auto rounded-sm bg-slate-600/50"></div></td>))}</tr>))}</tbody>
                </table>
              </div>
            </div>
          )}
          {activeTab === 'timeline' && (
            <div className="p-6">
              <h2 className="text-lg font-semibold mb-4 text-slate-300">Bi-Temporal Version Timeline</h2>
              <div className="bg-slate-800 rounded-lg border border-slate-700 p-8 min-h-[400px] flex items-center justify-center">
                <div className="text-center"><div className="text-6xl mb-4">⏳</div><p className="text-slate-400 mb-2">Semantic Time-Travel</p><p className="text-sm text-slate-500 max-w-md">Drag the timeline scrubber to reconstruct protocol state at any point in time.</p></div>
              </div>
            </div>
          )}
        </section>
        <aside className="col-span-3 border-l border-slate-700 bg-slate-800/30 overflow-y-auto">
          <div className="p-3 border-b border-slate-700 flex items-center justify-between">
            <h2 className="text-xs font-semibold text-amber-400 uppercase tracking-wider">Dependency Inspector</h2>
            {counts.errors > 0 && (<span className="text-xs bg-red-900 text-red-400 px-2 py-0.5 rounded-full">{counts.errors}</span>)}
          </div>
          <div className="p-4">
            {error && (<div className="mb-4 p-3 bg-red-900/20 border border-red-800 rounded"><p className="text-sm text-red-400">{error}</p></div>)}
            {!validationResults ? (<div className="text-slate-500 text-sm italic p-4">Run validation to see dependency checks</div>) : (
              <div className="space-y-3">
                {Object.values(validationResults)[0]?.errors?.map((error, idx) => (<div key={idx} className="p-3 bg-red-900/20 border border-red-800/50 rounded"><div className="flex items-start justify-between"><span className="text-xs font-mono text-red-400 font-semibold">ERROR</span><span className="text-xs text-slate-500 font-mono">{error.rule}</span></div><p className="text-sm text-red-300 mt-1">{error.message}</p></div>))}
                {Object.values(validationResults)[0]?.warnings?.map((warning, idx) => (<div key={idx} className="p-3 bg-amber-900/20 border border-amber-800/50 rounded"><div className="flex items-start justify-between"><span className="text-xs font-mono text-amber-400 font-semibold">WARNING</span><span className="text-xs text-slate-500 font-mono">{warning.rule}</span></div><p className="text-sm text-amber-300 mt-1">{warning.message}</p></div>))}
              </div>
            )}
            {selectedObject && (<div className="mt-6 pt-6 border-t border-slate-700"><h3 className="text-xs font-semibold text-slate-400 uppercase tracking-wider mb-3">Selected Object</h3><div className="bg-slate-800 rounded border border-slate-700 p-3"><div className="text-sm font-mono text-blue-400 mb-2">{selectedObject.name}</div><div className="text-xs text-slate-500 font-mono mb-2">ID: {selectedObject.id}</div><div className="text-xs text-slate-400">{selectedObject.description || 'No description'}</div></div></div>)}
          </div>
        </aside>
      </main>
    </div>
  );
};

export default ArchetypeIDE;
