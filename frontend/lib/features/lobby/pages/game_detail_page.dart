import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../../state/providers.dart';
import '../../../utils/rg.dart';
import '../widgets/game_card.dart';

class GameDetailPage extends ConsumerWidget {
  final String gameId;

  const GameDetailPage({
    super.key,
    required this.gameId,
  });

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final asyncGame = ref.watch(gameDetailProvider(gameId));
    final asyncSimilarGames = ref.watch(similarGamesProvider(gameId));
    final theme = Theme.of(context);
    final api = ref.read(apiClientProvider);

    return Scaffold(
      appBar: AppBar(
        title: asyncGame.maybeWhen(
          data: (game) => Text(game.title),
          orElse: () => const Text('Game Details'),
        ),
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () => context.go('/'),
        ),
      ),
      body: asyncGame.when(
        data: (game) {
          return SingleChildScrollView(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                // Hero image
                AspectRatio(
                  aspectRatio: 16 / 9,
                  child: game.imageUrl != null
                      ? Image.network(
                          game.imageUrl!,
                          fit: BoxFit.cover,
                          errorBuilder: (context, error, stackTrace) {
                            return Container(
                              color: theme.colorScheme.surfaceVariant,
                              child: const Icon(
                                Icons.casino,
                                size: 64,
                              ),
                            );
                          },
                        )
                      : Container(
                          color: theme.colorScheme.surfaceVariant,
                          child: const Icon(
                            Icons.casino,
                            size: 64,
                          ),
                        ),
                ),

                // Game info
                Padding(
                  padding: const EdgeInsets.all(16.0),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      // Title and provider
                      Text(
                        game.title,
                        style: theme.textTheme.headlineMedium?.copyWith(
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        'by ${game.provider}',
                        style: theme.textTheme.titleMedium?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                      const SizedBox(height: 16),

                      // Action buttons
                      Row(
                        children: [
                          Expanded(
                            child: FilledButton.icon(
                              onPressed: () {
                                api.sendEvent(
                                  gameId: game.id,
                                  eventType: 'spin',
                                  value: 1,
                                );
                                ScaffoldMessenger.of(context).showSnackBar(
                                  SnackBar(
                                    content: Text('Playing ${game.title}'),
                                  ),
                                );
                              },
                              icon: const Icon(Icons.play_arrow),
                              label: const Text('Play Now'),
                            ),
                          ),
                          const SizedBox(width: 8),
                          IconButton.filled(
                            onPressed: () {
                              api.sendEvent(
                                gameId: game.id,
                                eventType: 'fav_add',
                              );
                              ScaffoldMessenger.of(context).showSnackBar(
                                const SnackBar(
                                  content: Text('Added to favorites'),
                                ),
                              );
                            },
                            icon: const Icon(Icons.favorite_border),
                          ),
                        ],
                      ),
                      const SizedBox(height: 24),

                      // Game details grid
                      Card(
                        child: Padding(
                          padding: const EdgeInsets.all(16.0),
                          child: Column(
                            children: [
                              _buildDetailRow(
                                'Volatility',
                                game.volatility ?? 'N/A',
                                icon: Icons.trending_up,
                                color: RgUtils.getVolatilityColor(game.volatility),
                              ),
                              const Divider(),
                              _buildDetailRow(
                                'RTP',
                                RgUtils.getRtpPercentage(game.rtp),
                                icon: Icons.percent,
                              ),
                              const Divider(),
                              _buildDetailRow(
                                'Release Date',
                                game.releaseDate ?? 'N/A',
                                icon: Icons.calendar_today,
                              ),
                              if (game.languages != null && game.languages!.isNotEmpty) ...[
                                const Divider(),
                                _buildDetailRow(
                                  'Languages',
                                  game.languages!.join(', ').toUpperCase(),
                                  icon: Icons.language,
                                ),
                              ],
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(height: 16),

                      // Mechanics
                      if (game.mechanics.isNotEmpty) ...[
                        Text(
                          'Game Type',
                          style: theme.textTheme.titleMedium,
                        ),
                        const SizedBox(height: 8),
                        Wrap(
                          spacing: 8,
                          children: game.mechanics
                              .map((m) => Chip(
                                    label: Text(m.replaceAll('_', ' ')),
                                  ))
                              .toList(),
                        ),
                        const SizedBox(height: 16),
                      ],

                      // Features
                      if (game.featureTags.isNotEmpty) ...[
                        Text(
                          'Features',
                          style: theme.textTheme.titleMedium,
                        ),
                        const SizedBox(height: 8),
                        Wrap(
                          spacing: 8,
                          children: game.featureTags
                              .map((f) => Chip(
                                    label: Text(f.replaceAll('_', ' ')),
                                    backgroundColor: theme.colorScheme.primaryContainer,
                                  ))
                              .toList(),
                        ),
                        const SizedBox(height: 16),
                      ],

                      // Themes
                      if (game.themeTags.isNotEmpty) ...[
                        Text(
                          'Themes',
                          style: theme.textTheme.titleMedium,
                        ),
                        const SizedBox(height: 8),
                        Wrap(
                          spacing: 8,
                          children: game.themeTags
                              .map((t) => Chip(
                                    label: Text(t.replaceAll('_', ' ')),
                                    backgroundColor: theme.colorScheme.secondaryContainer,
                                  ))
                              .toList(),
                        ),
                        const SizedBox(height: 24),
                      ],

                      // Similar games section
                      Text(
                        'Similar Games',
                        style: theme.textTheme.headlineSmall,
                      ),
                      const SizedBox(height: 12),
                    ],
                  ),
                ),

                // Similar games carousel
                SizedBox(
                  height: 240,
                  child: asyncSimilarGames.when(
                    data: (games) {
                      if (games.isEmpty) {
                        return const Center(
                          child: Text('No similar games found'),
                        );
                      }
                      return ListView.separated(
                        scrollDirection: Axis.horizontal,
                        padding: const EdgeInsets.symmetric(horizontal: 16),
                        itemBuilder: (context, index) {
                          return GameCard(game: games[index]);
                        },
                        separatorBuilder: (context, index) {
                          return const SizedBox(width: 12);
                        },
                        itemCount: games.length,
                      );
                    },
                    loading: () => const Center(
                      child: CircularProgressIndicator(),
                    ),
                    error: (error, stack) => Center(
                      child: Text('Failed to load similar games: $error'),
                    ),
                  ),
                ),
                const SizedBox(height: 24),
              ],
            ),
          );
        },
        loading: () => const Center(
          child: CircularProgressIndicator(),
        ),
        error: (error, stack) => Center(
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              const Icon(
                Icons.error_outline,
                size: 64,
                color: Colors.red,
              ),
              const SizedBox(height: 16),
              Text(
                'Failed to load game',
                style: theme.textTheme.titleLarge,
              ),
              const SizedBox(height: 8),
              Text(error.toString()),
              const SizedBox(height: 16),
              FilledButton(
                onPressed: () => context.go('/'),
                child: const Text('Back to Home'),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildDetailRow(String label, String value, {IconData? icon, Color? color}) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8.0),
      child: Row(
        children: [
          if (icon != null) ...[
            Icon(icon, size: 20, color: color),
            const SizedBox(width: 8),
          ],
          Text(
            label,
            style: const TextStyle(fontWeight: FontWeight.w500),
          ),
          const Spacer(),
          Text(
            value,
            style: TextStyle(
              fontWeight: FontWeight.bold,
              color: color,
            ),
          ),
        ],
      ),
    );
  }
}
