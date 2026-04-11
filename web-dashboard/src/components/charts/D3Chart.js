import React, { useRef, useEffect } from 'react';

export default function D3Chart({ data }) {
    const chartRef = useRef(null);

    useEffect(() => {
        if (chartRef.current) {
            chartRef.current.innerHTML = "D3 Chart Data Visualized: " + JSON.stringify(data);
        }
    }, [data]);

    return <div ref={chartRef} className="d3-chart-container" />;
}
