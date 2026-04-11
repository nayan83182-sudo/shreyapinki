import React from 'react';
import MainLayout from '../components/layout/MainLayout';
import D3Chart from '../components/charts/D3Chart';
import useWebSocket from '../hooks/useWebSocket';

export default function Home() {
    const wsData = useWebSocket('ws://localhost:8000/ws');
    return (
        <MainLayout>
            <h1>Dashboard</h1>
            {wsData && <p>Latest WS Data: {wsData.message}</p>}
            <D3Chart data={{ findings: 5 }} />
        </MainLayout>
    );
}
