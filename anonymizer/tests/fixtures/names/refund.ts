import express, { Router as MakeRouter, json } from 'express';
import * as ledger from '../billing/ledger';
import type { Merchant } from '@acme/types';
const { Pool } = require('pg');

export interface RefundRequest { amountDue: number; merchantCode?: string }
enum RefundState { Pending, Settled = 2 }

export class RefundService extends BaseService implements Handler<RefundRequest> {
  private pool = new Pool({ connectionString: 'x', max: 5 });
  #retryBudget = 3;
  constructor(private readonly gateway: PaymentGateway) { super(); this.settled = 0; }

  async refund({ amountDue, merchantCode: code }: RefundRequest, ...audits: string[]): Promise<void> {
    const res = await fetch(ledger.urlFor(code), { method: 'POST', body: JSON.stringify({ amountDue, riskScore: 2 }), headers: { 'X-Acme': code } });
    const { data, customerEmail } = await res.json();
    const { rows } = await this.pool.query('select 1', [amountDue]);
    for (const row of rows) { this.gateway.payOut(row.customerEmail, amountDue); }
    const timeoutMs = 5; setTimeout(() => this.finish(RefundState.Settled), timeoutMs);
    console.log(`refund ${this.#retryBudget} ${data.name} ${customerEmail}`);
    const options = { timeoutMs, amountDue };
    client.send({ timeoutMs });
  }
}
