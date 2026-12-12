import { createContext, useContext } from 'react';

type Viewer = { open: (index: number) => void };

export const PhotoViewerContext = createContext<Viewer>({ open: () => {} });

export const usePhotoViewer = () => useContext(PhotoViewerContext);
