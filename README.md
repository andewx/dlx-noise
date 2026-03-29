# dlx-noise

2D noise image generator (PNG) with normal-map output as the current priority (normal maps first). Allows generation of seamless noise textures

## Build / Run

```bash
go run ./cmd/dlx-noise -out out.png
```

## Common usage

Normal map (default):

```bash
go run ./cmd/dlx-noise \
  -output normal \
  -noise perlin \
  -w 1024 -h 1024 \
  -frequency 6 \
  -octaves 5 \
  -strength 2.0 \
  -out normal.png
```

Seamless (tileable) normal map:

```bash
go run ./cmd/dlx-noise -seamless -output normal -noise simplex -out normal_tile.png
```

Height map:

```bash
go run ./cmd/dlx-noise -output height -noise worley -normalize=true -out height.png
```

Alpha map:

```bash
go run ./cmd/dlx-noise -output alpha -noise perlin -out alpha.png
```

Combine multiple noise sources:

```bash
go run ./cmd/dlx-noise -noise perlin+worley -combine add -out combined.png
```

## Notes

- Normal maps are generated from a height field using finite differences and a Z-dominant normal vector (blue channel is weighted high by construction).
- `-frequency` is interpreted as "cycles across the image" when `-seamless` is enabled.
