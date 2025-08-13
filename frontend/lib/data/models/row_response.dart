import 'game.dart';

class LobbyRow {
  final String title;
  final String reason;
  final List<Game> items;

  LobbyRow({
    required this.title,
    required this.reason,
    required this.items,
  });

  factory LobbyRow.fromJson(Map<String, dynamic> json) => LobbyRow(
        title: json['title'] ?? '',
        reason: json['reason'] ?? '',
        items: (json['items'] as List? ?? [])
            .map((e) => Game.fromJson(e as Map<String, dynamic>))
            .toList(),
      );

  Map<String, dynamic> toJson() => {
        'title': title,
        'reason': reason,
        'items': items.map((e) => e.toJson()).toList(),
      };
}

class HomeRows {
  final List<LobbyRow> rows;

  HomeRows({required this.rows});

  factory HomeRows.fromJson(Map<String, dynamic> json) => HomeRows(
        rows: (json['rows'] as List? ?? [])
            .map((e) => LobbyRow.fromJson(e as Map<String, dynamic>))
            .toList(),
      );

  Map<String, dynamic> toJson() => {
        'rows': rows.map((e) => e.toJson()).toList(),
      };
}
