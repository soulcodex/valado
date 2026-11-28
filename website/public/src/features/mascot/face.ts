const blinkCenters = [
  21.5, 27.8, 34.6, 40.1, 45.5, 52.2, 58.7, 64.4, 70.9, 77.3, 84.2, 91.1, 97.1,
  104.7, 112.2, 119.3, 125.6,
];
export const faceGeometry = {
  mouthPatch:
    'M547 557Q556 548 566 560Q627 594 687 560Q700 548 708 560Q718 570 707 599Q689 679 627 682Q565 680 549 599Q538 571 547 557Z',
  smile: 'M558 585Q627 615 695 585',
  eyes: [
    { name: 'left', cx: 468, cy: 527, rx: 55, ry: 63, rotation: 20 },
    { name: 'right', cx: 777, cy: 526, rx: 54, ry: 62, rotation: -15 },
  ],
} as const;
export type FacialPose = {
  readonly eyeOpen: number;
  readonly eyeOpacity: number;
  readonly gazeX: number;
  readonly gazeY: number;
  readonly mouthOpen: number;
  readonly mouthOpacity: number;
};
export function facialPose(time: number, talking: boolean): FacialPose {
  const blink = Math.max(
    ...blinkCenters.map((center) => {
      const distance = Math.abs(time - center) / 0.17;
      return distance < 1 ? (1 + Math.cos(distance * Math.PI)) / 2 : 0;
    }),
  );
  const eyeOpen = Math.max(0.025, 1 - blink);
  const mouthOpen = talking
    ? 0.17 +
      0.83 *
        Math.pow(
          Math.abs(Math.sin(time * 8.1 + Math.sin(time * 2.3) * 0.6)),
          0.8,
        )
    : 0.17;
  return {
    eyeOpen,
    eyeOpacity: Math.max(0, Math.min(1, (eyeOpen - 0.04) / 0.16)),
    gazeX: time < 111 ? -4 + Math.sin(time * 0.55) * 2 : Math.sin(time * 0.55),
    gazeY: time >= 42 && time < 49 ? -2 : Math.sin(time * 0.8),
    mouthOpen,
    mouthOpacity: mouthOpen > 0.34 ? 1 : 0,
  };
}
