<picture>
  <p style="text-align:center;" align="center">
<a href="https://meshery.io/">
<picture align="center">
<source media="(prefers-color-scheme: dark)" srcset="./img/readme/meshery-logo-dark-text-side.svg" width="70%" align="center" style="margin-bottom:20px;">
<source media="(prefers-color-scheme: light)" srcset="./img/readme/meshery-logo-light-text-side.svg" width="70%" align="center" style="margin-bottom:20px;">
<img alt="Shows an illustrated light mode meshery logo in light color mode and a dark mode meshery logo dark color mode." src="./img/readme/meshery-logo-light-text-side-new.svg" width="70%" align="center" style="margin-bottom:20px;"> </picture>
</a>

<br/><br/></p>
</picture>

# Meshery Adapter for Linkerd
<div align="center">

[![Docker Pulls](https://img.shields.io/docker/pulls/meshery/meshery-linkerd.svg)](https://hub.docker.com/r/meshery/meshery-linkerd)
[![Go Report Card](https://goreportcard.com/badge/github.com/meshery/meshery-linkerd)](https://goreportcard.com/report/github.com/meshery/meshery-linkerd)
[![Build Status](https://img.shields.io/github/actions/workflow/status/meshery/meshery-linkerd/multi-platform.yml?branch=master)](https://github.com/meshery/meshery-linkerd/actions)
[![GitHub](https://img.shields.io/github/license/meshery/meshery-linkerd.svg)](https://github.com/meshery/meshery-linkerd/blob/master/LICENSE)
[![GitHub issues by-label](https://img.shields.io/github/issues/meshery/meshery-linkerd/help%20wanted.svg)](https://github.com/meshery/meshery-linkerd/issues?q=is%3Aissue+is%3Aopen+label%3A%22help+wanted%22)
[![X Follow](https://img.shields.io/twitter/follow/meshery.svg?label=Follow&style=social)](https://x.com/intent/follow?screen_name=mesheryio)
[![Discuss Users](https://img.shields.io/discourse/users?server=https%3A%2F%2Fdiscuss.meshery.io)](https://discuss.meshery.io)
[![Slack](https://img.shields.io/badge/Slack-@meshery.svg?logo=slack)](http://slack.meshery.io)
[![CII Best Practices](https://bestpractices.coreinfrastructure.org/projects/3564/badge)](https://bestpractices.coreinfrastructure.org/projects/3564)
[![support: official](https://img.shields.io/badge/support-official-2f6feb)](https://github.com/meshery/meshery/blob/master/GOVERNANCE.md#extensions-githubcommeshery-extensions)

</div>

## Overview

The Linkerd adapter is a Meshery extension for managing Linkerd service meshes on Kubernetes.
It lets you install and remove Linkerd, deploy sample applications, and test mesh performance from Meshery.
For setup steps and examples, see the [Meshery Adapter for Linkerd documentation](https://docs.meshery.io/extensions/adapters/linkerd/).

<p style="clear:both;">
<h2><a href="https://meshery.io/">Meshery</a></h2>
<a href="https://meshery.io"><img src="/img/readme/meshery-logo-light-text.svg"
style="margin:10px;" width="125px" 
alt="Meshery - the Cloud Native Management Plane" align="left" /></a>
As a self-service engineering platform, <a href="https://meshery.io">Meshery</a> enables collaborative design and operation of cloud native infrastructure. Through it's extension points, Meshery offers the ability to optionally plugin adapters in order to more deeply integrate with specific systems like Linkerd. Deploy the Meshery Adapter for Linkerd in order to enable deeper lifecycle management of Linkerd service meshes.
<br /><br /><p align="center"><i>If you’re using Meshery or if you like the project, please <a href="https://github.com/meshery/meshery/stargazers">★</a> star this repository to show your support! 🤩</i></p>
</p>

<h2>Overview</h2>

<p>
The Meshery Adapter for Linkerd integrates Linkerd with Meshery, enabling Meshery to manage and operate Linkerd service mesh deployments through its adapter architecture.
</p>

<p>
The adapter provides:
</p>

<ul>
<li>Lifecycle management of Linkerd</li>
<li>Lifecycle management of sample applications</li>
<li>Performance management of Linkerd and its workloads, including Prometheus and Grafana integration</li>
<li>Configuration management of Linkerd</li>
<li>Custom configuration and service mesh pattern operations</li>
</ul>

<p>
For more information about the adapter and its capabilities, see the <a href="https://docs.meshery.io/extensions/adapters/linkerd/">Meshery Adapter for Linkerd documentation</a>.
</p>

<p style="clear:both;">
<h2><a name="contributing"></a><a name="community"></a> <a href="https://slack.meshery.io">Community</a> and <a href="https://docs.meshery.io/project/contributing">Contributing</a></h2>
Our projects are community-built and welcome collaboration. 👍 Be sure to see the <a href="https://docs.meshery.io/project/contributing">Contributor Journey Map</a> for a tour of resources available to you and jump into our <a href="https://slack.meshery.io">Slack</a>! Contributors are expected to adhere to the <a href="https://github.com/cncf/foundation/blob/master/code-of-conduct.md">CNCF Code of Conduct</a>.

<a href="https://slack.meshery.io"><img alt="Meshery Slack" src="img/readme/slack-128.png" style="margin-left:10px;padding-top:5px;" width="110px" align="right" /></a>

<a href="https://meshery.io/community"><img alt="Meshery Community" src="img/readme/community.svg" style="margin-right:8px;padding-top:5px;" width="140px" align="left" /></a>

<p>
✔️ <em><strong>Join</strong></em> any or all of the weekly meetings on the <a href="https://meshery.io/calendar">community calendar</a>.<br />
✔️ <em><strong>Watch</strong></em> community <a href="https://www.youtube.com/@mesheryio?sub_confirmation=1">meeting recordings</a>.<br />
✔️ <em><strong>To access the Community Drive</strong></em>, fill <a href="https://meshery.io/newcomers">Community Member Form</a>.<br />
✔️ <em><strong>Discuss</strong></em> in the <a href="https://discuss.meshery.io">Community Forum</a>.<br />
</p>
<p align="center">
<i>Not sure where to start?</i> Grab an open issue with the <a href="https://github.com/issues?q=is%3Aopen%20is%3Aissue%20archived%3Afalse%20(org%3Ameshery%20OR%20org%3Aservice-mesh-performance%20OR%20org%3Aservice-mesh-patterns%20OR%20org%3Ameshery-extensions)%20label%3A%22help%20wanted%22%20">help-wanted label</a>.
</p>

**License**

This repository and site are available as open source under the terms of the [Apache 2.0 License](https://opensource.org/licenses/Apache-2.0).
