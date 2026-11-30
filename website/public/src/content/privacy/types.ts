export type PrivacyReference =
  | 'contact'
  | 'provider'
  | 'transfers'
  | 'cookies'
  | 'accessCookies'
  | 'accessLogs'
  | 'authority'
  | 'logs'
  | 'traces';
export type PrivacySection =
  | 'operator'
  | 'data'
  | 'purpose'
  | 'cookies'
  | 'hosting'
  | 'retention'
  | 'rights';

export type PrivacyCopy = {
  readonly meta: {
    readonly title: string;
    readonly description: string;
    readonly socialDescription: string;
  };
  readonly title: string;
  readonly intro: string;
  readonly updated: string;
  readonly back: string;
  readonly sections: Readonly<
    Record<
      PrivacySection,
      {
        readonly title: string;
        readonly paragraphs: readonly string[];
        readonly links?: readonly {
          readonly reference: PrivacyReference;
          readonly label: string;
        }[];
      }
    >
  >;
};
