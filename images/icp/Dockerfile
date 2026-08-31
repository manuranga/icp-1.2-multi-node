FROM eclipse-temurin:17-jdk
COPY dist /opt/icp
WORKDIR /opt/icp
RUN chmod +x bin/*.sh
EXPOSE 9743
CMD ["bash", "bin/dashboard.sh"]
