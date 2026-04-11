import React, { useEffect, useState } from 'react';

const App = () => {
  const [state, setState] = useState(null);

  useEffect(() => {
    // In a real Next.js/React app, this would fetch from the Go backend
    // fetch('/api/state')
    //   .then(res => res.json())
    //   .then(data => setState(data));

    // For scaffolding, we mock the initial response
    setState({
      status: 'operational',
      message: 'Archetype Compute-Centric Design Engine initialized.',
      cohorts: [
        { id: 'c1', name: 'Adult Phase II', description: 'Standard treatment arm' },
        { id: 'c2', name: 'Pediatric', description: 'Exploratory arm requiring strict volume limits' }
      ]
    });
  }, []);

  return (
    <div className="min-h-screen bg-slate-900 text-slate-200 p-8 font-sans">
      <header className="mb-8 border-b border-slate-700 pb-4">
        <h1 className="text-3xl font-bold tracking-tight">Archetype</h1>
        <p className="text-sm text-slate-400 mt-2 font-mono">Compute-Aided Clinical Design (CACD)</p>
      </header>

      {state && (
        <main className="grid grid-cols-12 gap-6">
          <section className="col-span-3 bg-slate-800 rounded-md p-4 border border-slate-700">
            <h2 className="text-lg font-semibold mb-4 text-slate-300">Relational Graph</h2>
            <ul className="space-y-2">
              {state.cohorts.map(cohort => (
                <li key={cohort.id} className="p-2 bg-slate-700 rounded text-sm cursor-pointer hover:bg-slate-600 transition-colors">
                  {cohort.name}
                </li>
              ))}
            </ul>
          </section>

          <section className="col-span-6 bg-slate-800 rounded-md p-4 border border-slate-700 min-h-[400px]">
            <h2 className="text-lg font-semibold mb-4 text-slate-300">Central Canvas</h2>
            <div className="flex items-center justify-center h-full text-slate-500 italic">
              Node-based logic editor goes here...
            </div>
          </section>

          <section className="col-span-3 bg-slate-800 rounded-md p-4 border border-slate-700">
            <h2 className="text-lg font-semibold mb-4 text-amber-500">Inspector Warnings</h2>
            <div className="p-3 bg-amber-500/10 border border-amber-500/30 rounded text-amber-400 text-xs font-mono">
              Constraint Violation: Total blood draw volume for Day 1 assessments (45mL) exceeds pediatric safety limits for this weight class.
            </div>
          </section>
        </main>
      )}
    </div>
  );
};

export default App;
