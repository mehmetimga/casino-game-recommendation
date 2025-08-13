import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../../../state/providers.dart';
import '../../../utils/rg.dart';
import '../widgets/row_section.dart';
import '../widgets/rg_banner.dart';

class HomePage extends ConsumerWidget {
  const HomePage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final asyncRows = ref.watch(homeRecommendationsProvider);
    final sessionTimer = ref.watch(sessionTimerProvider);
    final rgState = ref.watch(rgStateProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Casino Lobby'),
        actions: [
          // Session timer
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 8.0),
            child: Chip(
              avatar: const Icon(Icons.timer, size: 18),
              label: Text(_formatDuration(sessionTimer)),
            ),
          ),
          // Settings button
          IconButton(
            icon: const Icon(Icons.settings),
            onPressed: () => context.go('/settings'),
          ),
        ],
      ),
      body: Column(
        children: [
          // RG Banner
          if (rgState.isSelfExcluded || rgState.isOnCoolOff)
            const RgBanner(),
          
          // Main content
          Expanded(
            child: asyncRows.when(
              data: (data) {
                if (data.rows.isEmpty) {
                  return const Center(
                    child: Text('No recommendations available'),
                  );
                }
                
                return RefreshIndicator(
                  onRefresh: () async {
                    ref.invalidate(homeRecommendationsProvider);
                  },
                  child: ListView.separated(
                    padding: const EdgeInsets.all(16),
                    itemBuilder: (context, index) {
                      return RowSection(row: data.rows[index]);
                    },
                    separatorBuilder: (context, index) {
                      return const SizedBox(height: 24);
                    },
                    itemCount: data.rows.length,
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
                      'Failed to load recommendations',
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    const SizedBox(height: 8),
                    Text(
                      error.toString(),
                      style: Theme.of(context).textTheme.bodyMedium,
                      textAlign: TextAlign.center,
                    ),
                    const SizedBox(height: 16),
                    FilledButton(
                      onPressed: () {
                        ref.invalidate(homeRecommendationsProvider);
                      },
                      child: const Text('Retry'),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
      floatingActionButton: sessionTimer.inMinutes >= 30
          ? FloatingActionButton.extended(
              onPressed: () {
                RgUtils.showRealityCheck(context, sessionTimer);
              },
              icon: const Icon(Icons.alarm),
              label: const Text('Take a break'),
              backgroundColor: Colors.orange,
            )
          : null,
    );
  }

  String _formatDuration(Duration duration) {
    final hours = duration.inHours;
    final minutes = duration.inMinutes % 60;
    final seconds = duration.inSeconds % 60;
    
    if (hours > 0) {
      return '${hours.toString().padLeft(2, '0')}:${minutes.toString().padLeft(2, '0')}:${seconds.toString().padLeft(2, '0')}';
    } else {
      return '${minutes.toString().padLeft(2, '0')}:${seconds.toString().padLeft(2, '0')}';
    }
  }
}
