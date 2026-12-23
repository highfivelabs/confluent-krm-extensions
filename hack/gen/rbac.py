#!/usr/bin/env python3
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
"""Generate the manager's resource rules from the installed CRD bundle."""

import sys
from collections import defaultdict
from pathlib import Path

import yaml

BEGIN = '# BEGIN generated CRD rules (hack/gen/rbac.py)\n'
END = '# END generated CRD rules\n'


def format_rule(group, resources, verbs):
    return (
        f'- apiGroups: [{group}]\n'
        f'  resources: [{", ".join(resources)}]\n'
        f'  verbs: [{", ".join(verbs)}]\n'
    )


def rules_for_bundle(crd_dir):
    installed = yaml.safe_load((crd_dir / 'kustomization.yaml').read_text())
    groups = defaultdict(list)
    for resource in installed['resources']:
        crd = yaml.safe_load((crd_dir / resource).read_text())
        group = crd['spec']['group']
        names = crd['spec']['names']
        if group == 'core.confluent.hfl.dev' and names['kind'] == 'Connection':
            yield format_rule(group, [names['plural']], ['get', 'list', 'watch'])
        else:
            groups[group].append(names['plural'])
    for group, resources in sorted(groups.items()):
        resources = sorted(set(resources))
        for suffix, verbs in (
            ('', ['get', 'list', 'watch', 'update', 'patch']),
            ('/status', ['get', 'update', 'patch']),
            ('/finalizers', ['update']),
        ):
            yield format_rule(group, [name + suffix for name in resources], verbs)


def main(root):
    path = root / 'config' / 'rbac' / 'rbac.yaml'
    text = path.read_text()
    before, rules = text.split(BEGIN)
    _, after = rules.split(END)
    generated = ''.join(rules_for_bundle(root / 'config' / 'crds'))
    path.write_text(before + BEGIN + generated + END + after)


if __name__ == '__main__':
    main(Path(sys.argv[1]))
