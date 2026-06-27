'use client';

import { useState, useEffect, useCallback } from 'react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';

interface Todo {
  id: number;
  title: string;
  is_completed: boolean;
  created_at: string;
}

// Simulated JWT tokens for two tenants
const TENANT_TOKENS = {
  A: btoa(JSON.stringify({ tenant_id: 'tenant-A', user_id: 'user-1', exp: Date.now() / 1000 + 86400 })),
  B: btoa(JSON.stringify({ tenant_id: 'tenant-B', user_id: 'user-2', exp: Date.now() / 1000 + 86400 })),
};

import TodosPageClient from './TodosPageClient';

export default async function TodosPage({
  searchParams,
}: {
  searchParams: Promise<{ tenant?: string }>;
}) {
  const params = await searchParams;
  const tenantParam = params.tenant || 'A';
  return <TodosPageClient tenantParam={tenantParam} />;
}
