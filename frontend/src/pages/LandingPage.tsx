import NavBar from '../components/NavBar';
import Hero from '../components/Hero';
import Problem from '../components/Problem';
import Audiences from '../components/Audiences';
import HowItWorks from '../components/HowItWorks';
import Safety from '../components/Safety';
import Compare from '../components/Compare';
import Faq from '../components/Faq';

function LandingPage() {
  return (
    <div className="landing-page">
      <NavBar />
      <main>
        <Hero />
        <Problem />
        <Audiences />
        <HowItWorks />
        <Safety />
        <Compare />
        <Faq />
      </main>
    </div>
  );
}

export default LandingPage;
