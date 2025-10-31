'use client';

import { createContext, useContext, useState, ReactNode } from 'react';

type BillingCycle = 'monthly' | 'yearly';

interface BillingContextType {
  billingCycle: BillingCycle;
  setBillingCycle: (cycle: BillingCycle) => void;
}

const BillingContext = createContext<BillingContextType | undefined>(undefined);

export function BillingProvider({ children }: { children: ReactNode }) {
  const [billingCycle, setBillingCycle] = useState<BillingCycle>('monthly');

  return (
    <BillingContext.Provider value={{ billingCycle, setBillingCycle }}>
      {children}
    </BillingContext.Provider>
  );
}

export function useBilling() {
  const context = useContext(BillingContext);
  if (!context) {
    throw new Error('useBilling must be used within a BillingProvider');
  }
  return context;
}

