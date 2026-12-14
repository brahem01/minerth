import './style.css'

document.querySelector<HTMLDivElement>('#app')!.innerHTML = `
  <main>
    <h1>Minerth</h1>
    <canvas id="map" width="960" height="540" aria-label="Minerth match map"></canvas>
    <aside id="inspector" aria-live="polite">
      <h2>Tile inspector</h2>
      <p>Select a tile to inspect it.</p>
    </aside>
  </main>
`
