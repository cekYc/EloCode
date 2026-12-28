import { useState } from 'react';
import { OrderRow } from './OrderRow';
export default function RefundPanel({ customerId, onSettled, ...rest }) {
  const [amountDue, setAmountDue] = useState(0);
  return (
    <section className="acme" onClick={() => setAmountDue(amountDue + 1)} style={{ color: 'red' }}>
      <OrderRow customerId={customerId} onSettled={onSettled} {...rest}>Refund for customerId</OrderRow>
    </section>
  );
}
module.exports = { RefundPanel, amountDue: 1 };
