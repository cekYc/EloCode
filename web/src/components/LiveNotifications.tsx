import { useAuth } from '../hooks/useAuth';
import { useLiveEvent } from '../hooks/useLive';
import { useToast } from '../hooks/useToasts';
import { languageName } from '../lib/languages';

/** Turns events that concern the signed-in user into notifications. */
export default function LiveNotifications() {
  const { refresh } = useAuth();
  const show = useToast();

  useLiveEvent('elo_update', (reward) => {
    const bounty = reward.bountyAwarded ? ` and ${reward.bountyAwarded} tokens` : '';
    show({
      kind: 'success',
      title: 'Your answer was accepted',
      body: `+${reward.eloDelta} in ${languageName(reward.language)} (now ${reward.newElo})${bounty}`,
      link: `/arena/${reward.questionId}`,
    });
    void refresh();
  });

  useLiveEvent('expert_routed', (match) => show({
    title: 'A question for you',
    body: `${match.questionTitle} (${languageName(match.language)}, ${match.difficulty})`,
    link: `/arena/${match.questionId}`,
  }));

  useLiveEvent('notification', ({ match }) => show({
    title: 'An expert was found',
    body: `${match.expertUsername} was asked to look at “${match.questionTitle}”`,
    link: `/arena/${match.questionId}`,
  }));

  return null;
}
