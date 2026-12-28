import { Link } from 'react-router-dom';
import { Code } from '../components/Code';
import { useQuery } from '../hooks/useQuery';
import { api } from '../lib/api';
import { number, plural } from '../lib/format';
import { RANKS, tierClass } from '../lib/rank';

// Real input and output of the anonymizer.
const ORIGINAL = `func refundAcmeOrder(id int) error {
    dbUrl := "postgres://admin:Tr0ub4dor@10.4.2.17/acme"
    paymentKey := "sk_live_4eC39HqLyjWDarjtT1zdp7dc"
    conn, err := sql.Open("postgres", dbUrl)
    if err != nil {
        return err
    }
    return sendRefund(conn, paymentKey, id)
}`;
const MASKED = `func func_1(id int) error {
    var_1 := "driver://user:pass@host:port/db"
    var_2 := "sk_test_REDACTED_STRIPE_KEY"
    conn, err := sql.Open("postgres", var_1)
    if err != nil {
        return err
    }
    return sendRefund(conn, var_2, id)
}`;

export default function Landing() {
  const { data: stats } = useQuery(api.getStats, []);

  return (
    <div className="container">
      <section className="hero">
        <div className="hero-text">
          <h1>Get your code reviewed without showing your secrets</h1>
          <p>
            EloCode replaces passwords, keys and your own names before anyone else sees your code.
            Then it finds a reviewer whose rating in that language fits the problem.
          </p>
          <div className="row">
            <Link to="/arena/new" className="button primary">Ask a question</Link>
            <Link to="/arena" className="button">Browse questions</Link>
          </div>
          {stats && (
            <p className="muted small tabular" style={{ fontSize: '0.9375rem' }}>
              {plural(stats.totalQuestions, 'question')}, {number(stats.totalSolved)} solved, {number(stats.onlineNow)} online now
            </p>
          )}
        </div>
        <div className="masking">
          <div className="panel">
            <div className="panel-header"><h3>What you write</h3></div>
            <Code code={ORIGINAL} language="go" />
          </div>
          <div className="panel">
            <div className="panel-header"><h3>What reviewers see</h3></div>
            <Code code={MASKED} language="go" compareWith={ORIGINAL} />
          </div>
        </div>
      </section>

      <section className="section">
        <h2>How it works</h2>
        <ol className="steps">
          <li>
            <h3>1. Share the part that fails</h3>
            <p>Paste it here, or send it from your terminal with <code>elocode push</code>. You can check the masked version first.</p>
          </li>
          <li>
            <h3>2. A matching reviewer is asked</h3>
            <p>Reviewers have a separate rating for every language. Harder questions go to higher ratings.</p>
          </li>
          <li>
            <h3>3. Accept the answer that works</h3>
            <p>The solver receives your bounty and a higher rating. With <code>elocode fix --apply</code> the solution lands in your file.</p>
          </li>
        </ol>
      </section>

      <section className="section">
        <h2>Ratings and ranks</h2>
        <ul className="rank-scale">
          {RANKS.map(({ tier, from }) => (
            <li key={tier} className={`rank ${tierClass(tier)}`}>{tier}<span>{from ? `from ${from}` : 'below 1000'}</span></li>
          ))}
        </ul>
      </section>
    </div>
  );
}
