Kit::Engine.routes.draw do
  # As admin dashboards' registries do: each registered action routes
  # straight to its controller's action endpoint.
  Kit.actions.each { |a| match a[:path], to: a[:controller].constantize.action(a[:action]), via: a[:via] }
end
