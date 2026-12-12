import { PhotoViewerProvider } from '../components/PhotoViewer';
import NavBar from '../components/NavBar';
import Hero from '../components/Hero';
import Problem from '../components/Problem';
import Audiences from '../components/Audiences';
import HowItWorks from '../components/HowItWorks';
import Safety from '../components/Safety';
import Compare from '../components/Compare';
import Faq from '../components/Faq';
import Cta from '../components/Cta';
import Footer from '../components/Footer';

function LandingPage() {
  return (
    <PhotoViewerProvider>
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
          <Cta />
        </main>
        <Footer />
      </div>
    </PhotoViewerProvider>
  );
}

export default LandingPage;
