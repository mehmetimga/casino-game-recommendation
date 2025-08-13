class UserPreferences {
  final List<String> languages;
  final List<String> providers;
  final List<String> mechanics;
  final List<String> excludedThemes;
  final List<String> jurisdictions;
  final List<String> devices;
  final String maxAgeRating;
  final int discoveryBias;
  final int popularityWeight;

  UserPreferences({
    this.languages = const ['en'],
    this.providers = const [],
    this.mechanics = const [],
    this.excludedThemes = const [],
    this.jurisdictions = const [],
    this.devices = const ['desktop', 'mobile'],
    this.maxAgeRating = '18+',
    this.discoveryBias = 25,
    this.popularityWeight = 25,
  });

  factory UserPreferences.fromJson(Map<String, dynamic> json) {
    return UserPreferences(
      languages: List<String>.from(json['languages'] ?? ['en']),
      providers: List<String>.from(json['providers'] ?? []),
      mechanics: List<String>.from(json['mechanics'] ?? []),
      excludedThemes: List<String>.from(json['excluded_themes'] ?? []),
      jurisdictions: List<String>.from(json['jurisdictions'] ?? []),
      devices: List<String>.from(json['devices'] ?? ['desktop', 'mobile']),
      maxAgeRating: json['max_age_rating'] ?? '18+',
      discoveryBias: json['discovery_bias'] ?? 25,
      popularityWeight: json['popularity_weight'] ?? 25,
    );
  }

  Map<String, dynamic> toJson() => {
        'languages': languages,
        'providers': providers,
        'mechanics': mechanics,
        'excluded_themes': excludedThemes,
        'jurisdictions': jurisdictions,
        'devices': devices,
        'max_age_rating': maxAgeRating,
        'discovery_bias': discoveryBias,
        'popularity_weight': popularityWeight,
      };

  UserPreferences copyWith({
    List<String>? languages,
    List<String>? providers,
    List<String>? mechanics,
    List<String>? excludedThemes,
    List<String>? jurisdictions,
    List<String>? devices,
    String? maxAgeRating,
    int? discoveryBias,
    int? popularityWeight,
  }) {
    return UserPreferences(
      languages: languages ?? this.languages,
      providers: providers ?? this.providers,
      mechanics: mechanics ?? this.mechanics,
      excludedThemes: excludedThemes ?? this.excludedThemes,
      jurisdictions: jurisdictions ?? this.jurisdictions,
      devices: devices ?? this.devices,
      maxAgeRating: maxAgeRating ?? this.maxAgeRating,
      discoveryBias: discoveryBias ?? this.discoveryBias,
      popularityWeight: popularityWeight ?? this.popularityWeight,
    );
  }
}
