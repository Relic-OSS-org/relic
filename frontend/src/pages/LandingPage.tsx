import NavBar from '../components/NavBar';
import Hero from '../components/Hero';
import Problem from '../components/Problem';
import Audiences from '../components/Audiences';
import HowItWorks from '../components/HowItWorks';

function LandingPage() {
  return (
    <div className="landing-page">
      <NavBar />
      <main>
        <Hero />
        <Problem />
        <Audiences />
        <HowItWorks />
      </main>
    </div>
  );
}

export default LandingPage;
