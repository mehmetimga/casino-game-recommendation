class Game {
  final String id;
  final String title;
  final String provider;
  final List<String> mechanics;
  final List<String> featureTags;
  final List<String> themeTags;
  final String? volatility;
  final double? rtp;
  final double? popularity;
  final String? imageUrl;
  final List<String>? devices;
  final List<String>? languages;
  final String? ageRating;
  final String? releaseDate;

  Game({
    required this.id,
    required this.title,
    required this.provider,
    required this.mechanics,
    required this.featureTags,
    required this.themeTags,
    this.volatility,
    this.rtp,
    this.popularity,
    this.imageUrl,
    this.devices,
    this.languages,
    this.ageRating,
    this.releaseDate,
  });

  factory Game.fromJson(Map<String, dynamic> json) => Game(
        id: json['game_id'] ?? json['id'] ?? '',
        title: json['title'] ?? 'Unknown Game',
        provider: json['provider'] ?? '',
        mechanics: List<String>.from(json['mechanics'] ?? []),
        featureTags: List<String>.from(json['feature_tags'] ?? []),
        themeTags: List<String>.from(json['theme_tags'] ?? []),
        volatility: json['volatility'],
        rtp: (json['rtp'] as num?)?.toDouble(),
        popularity: (json['popularity'] as num?)?.toDouble(),
        imageUrl: json['image_url'],
        devices: json['devices'] != null
            ? List<String>.from(json['devices'])
            : null,
        languages: json['languages'] != null
            ? List<String>.from(json['languages'])
            : null,
        ageRating: json['age_rating'],
        releaseDate: json['release_date'],
      );

  Map<String, dynamic> toJson() => {
        'game_id': id,
        'title': title,
        'provider': provider,
        'mechanics': mechanics,
        'feature_tags': featureTags,
        'theme_tags': themeTags,
        'volatility': volatility,
        'rtp': rtp,
        'popularity': popularity,
        'image_url': imageUrl,
        'devices': devices,
        'languages': languages,
        'age_rating': ageRating,
        'release_date': releaseDate,
      };
}
