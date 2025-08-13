import 'package:flutter/material.dart';

class RgSession {
  final DateTime start;
  final Duration limit;

  RgSession({
    required this.start,
    this.limit = const Duration(hours: 1),
  });

  bool get isDue => DateTime.now().difference(start) > limit;

  Duration get elapsed => DateTime.now().difference(start);

  Duration get remaining {
    final diff = limit - elapsed;
    return diff.isNegative ? Duration.zero : diff;
  }

  String get remainingFormatted {
    final rem = remaining;
    final hours = rem.inHours;
    final minutes = rem.inMinutes % 60;
    final seconds = rem.inSeconds % 60;
    
    if (hours > 0) {
      return '${hours}h ${minutes}m';
    } else if (minutes > 0) {
      return '${minutes}m ${seconds}s';
    } else {
      return '${seconds}s';
    }
  }

  String get elapsedFormatted {
    final hours = elapsed.inHours;
    final minutes = elapsed.inMinutes % 60;
    
    if (hours > 0) {
      return '${hours}h ${minutes}m';
    } else {
      return '${minutes}m';
    }
  }
}

class RgUtils {
  static void showRealityCheck(BuildContext context, Duration sessionTime) {
    showDialog(
      context: context,
      barrierDismissible: false,
      builder: (context) => AlertDialog(
        title: const Text('Reality Check'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(
              Icons.timer_outlined,
              size: 48,
              color: Colors.orange,
            ),
            const SizedBox(height: 16),
            Text(
              'You\'ve been playing for ${_formatDuration(sessionTime)}',
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            const Text(
              'Remember to take regular breaks and play responsibly.',
              textAlign: TextAlign.center,
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Continue Playing'),
          ),
          FilledButton(
            onPressed: () {
              Navigator.of(context).pop();
              // Could trigger a cool-off period here
            },
            child: const Text('Take a Break'),
          ),
        ],
      ),
    );
  }

  static String _formatDuration(Duration duration) {
    final hours = duration.inHours;
    final minutes = duration.inMinutes % 60;
    
    if (hours > 0) {
      return '$hours hour${hours > 1 ? 's' : ''} and $minutes minute${minutes != 1 ? 's' : ''}';
    } else {
      return '$minutes minute${minutes != 1 ? 's' : ''}';
    }
  }

  static Color getVolatilityColor(String? volatility) {
    switch (volatility?.toLowerCase()) {
      case 'low':
        return Colors.green;
      case 'medium':
        return Colors.orange;
      case 'high':
        return Colors.red;
      default:
        return Colors.grey;
    }
  }

  static String getRtpPercentage(double? rtp) {
    if (rtp == null) return 'N/A';
    return '${(rtp * 100).toStringAsFixed(1)}%';
  }
}
