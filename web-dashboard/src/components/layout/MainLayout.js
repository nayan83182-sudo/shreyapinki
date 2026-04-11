import React from 'react';

export default function MainLayout({ children }) {
    return (
        <div className="dark:bg-gray-900 dark:text-white min-h-screen">
            <header className="p-4 border-b border-gray-800">DevSphere Web Dashboard</header>
            <main className="p-4">{children}</main>
        </div>
    );
}
