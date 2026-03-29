// [traces-to: FE-INC-02.1]
import React, { forwardRef } from 'react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/utils/cn';
import type { CategoryTreeNode } from '../types';

export interface CategoryTreeProps extends React.HTMLAttributes<HTMLDivElement> {
  nodes?: CategoryTreeNode[];
  isLoading?: boolean;
  selectedNodeId?: string;
  onSelectNode?: (nodeId: string) => void;
  onToggleExpand?: (nodeId: string) => void;
}

const CategoryTree = forwardRef<HTMLDivElement, CategoryTreeProps>(
  ({ className, nodes: _nodes, isLoading: _isLoading, selectedNodeId: _selectedNodeId, onSelectNode: _onSelectNode, onToggleExpand: _onToggleExpand, ...props }, ref) => {
    const { t } = useTranslation('categories');

    return (
      <div ref={ref} className={cn('mdt-w-full', className)} role="tree" aria-label={t('category_tree_label', 'Category tree')} {...props}>
        <p className="mdt-text-sm mdt-text-muted-foreground">{t('tree_placeholder', 'Category tree')}</p>
      </div>
    );
  },
);

CategoryTree.displayName = 'CategoryTree';

export { CategoryTree };
