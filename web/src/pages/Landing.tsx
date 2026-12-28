import { Link } from 'react-router-dom';
import { Code } from '../components/Code';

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
    return func_2(conn, var_2, id)
}`;

const COMMANDS = `elocode-mask learn                        # read the project once
elocode-mask mask refund.go --note --copy # paste this into the AI
elocode-mask restore --paste              # its answer, in your names`;

export default function Landing() {
  return (
    <div className="container">
      <section className="hero">
        <div className="hero-text">
          <h1>Use AI on code you cannot share</h1>
          <p>
            EloCode replaces secrets and your own names before an AI sees your code.
            When the answer comes back, it puts your names in again.
          </p>
          <div className="row">
            <Link to="/mask" className="button primary">Mask some code</Link>
            <Link to="/arena" className="button">Ask a person</Link>
          </div>
          <p className="small">Free, open source, no account needed.</p>
        </div>
        <div className="masking">
          <div className="panel">
            <div className="panel-header"><h3>Your code</h3></div>
            <Code code={ORIGINAL} language="go" />
          </div>
          <div className="panel">
            <div className="panel-header"><h3>What the AI sees</h3></div>
            <Code code={MASKED} language="go" compareWith={ORIGINAL} />
          </div>
        </div>
      </section>

      <section className="section">
        <h2>How it works</h2>
        <ol className="steps">
          <li>
            <h3>1. Mask</h3>
            <p>Passwords, keys and names are replaced. Library calls stay as they are, so the code can still be understood and usually still compiles.</p>
          </li>
          <li>
            <h3>2. Ask any AI</h3>
            <p>Paste the masked code into the chat you already use. Names that might be yours but stayed readable are listed first.</p>
          </li>
          <li>
            <h3>3. Restore</h3>
            <p>Paste the answer back. <code>func_1</code> becomes your function again, in the text and in the code.</p>
          </li>
        </ol>
      </section>

      <section className="section">
        <h2>For code that may not leave your computer</h2>
        <p className="section-intro">The command line tool does the same without a server, an account or a network connection. It keeps names the same across all files of a project.</p>
        <div className="panel"><Code code={COMMANDS} language="bash" /></div>
      </section>

      <section className="section">
        <h2>When the AI is stuck too</h2>
        <p className="section-intro">
          Share the masked code with a developer who is rated in that language, and offer a bounty for the answer. <Link to="/arena">See open questions</Link>
        </p>
      </section>
    </div>
  );
}
