import 'package:flutter/material.dart';
import '../../../data/models/row_response.dart';
import 'game_card.dart';

class RowSection extends StatelessWidget {
  final LobbyRow row;

  const RowSection({
    super.key,
    required this.row,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        // Title and reason
        Row(
          children: [
            Text(
              row.title,
              style: theme.textTheme.headlineSmall?.copyWith(
                fontWeight: FontWeight.bold,
              ),
            ),
            const SizedBox(width: 12),
            Chip(
              label: Text(
                _getReasonText(row.reason),
                style: theme.textTheme.labelSmall,
              ),
              backgroundColor: theme.colorScheme.secondaryContainer,
            ),
          ],
        ),
        const SizedBox(height: 12),
        
        // Game cards
        SizedBox(
          height: 240,
          child: ListView.separated(
            scrollDirection: Axis.horizontal,
            itemBuilder: (context, index) {
              return GameCard(game: row.items[index]);
            },
            separatorBuilder: (context, index) {
              return const SizedBox(width: 12);
            },
            itemCount: row.items.length,
          ),
        ),
      ],
    );
  }

  String _getReasonText(String reason) {
    switch (reason) {
      case 'similar_to_profile':
        return 'Based on your play';
      case 'same_type_users':
        return 'Popular with similar players';
      case 'fresh_plus_pop':
        return 'Trending now';
      case 'popular':
        return 'Most played';
      case 'general':
        return 'Recommended';
      default:
        return reason;
    }
  }
}
