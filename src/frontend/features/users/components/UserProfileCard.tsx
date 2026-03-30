// [traces-to: FE-FND-02.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { User } from '../types';

export interface UserProfileCardProps extends React.HTMLAttributes<HTMLDivElement> {
  user?: User;
}

const UserProfileCard = forwardRef<HTMLDivElement, UserProfileCardProps>(
  ({ className, user: _user, ...props }, ref) => {
    const { t } = useTranslation('users');

    // TODO: Render user profile data when implementing US-FND-02.1.01
    return (
      <div
        ref={ref}
        className={cn(
          'mdt-rounded-lg mdt-border mdt-border-border mdt-bg-background mdt-p-4',
          className,
        )}
        aria-label={t('profile_card_label', 'User profile')}
        {...props}
      >
        <p className="mdt-text-sm mdt-text-muted-foreground">
          {t('profile_placeholder', 'User profile card')}
        </p>
      </div>
    );
  },
);

UserProfileCard.displayName = 'UserProfileCard';

export { UserProfileCard };
