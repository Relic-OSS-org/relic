import NavBar from '../components/NavBar';
import Hero from '../components/Hero';

function LandingPage() {
  return (
    <div className="landing-page">
      <NavBar />
      <main>
        <Hero />
      </main>
    </div>
  );
}

export default LandingPage;
