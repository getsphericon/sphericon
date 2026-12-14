package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Sending domain (ADR 0010). sphericon generates the DKIM keypair; the caller publishes theDKIM TXT record. The private key is never returned. `verified` is re-checked in thebackground: the domain loses it (`verificationLostAt`) if the DNS record disappears. Its`verifiedAt` is kept after a loss: `verified` means a `verifiedAt` and no `verificationLostAt`since.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingDomainResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendingDomainResource} and sets the default values.
     */
    public SendingDomainResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendingDomainResource}
     */
    @jakarta.annotation.Nonnull
    public static SendingDomainResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendingDomainResource();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the defaultReplyTo property value. The default `Reply-To` every email from the domain carries unless the message names its own; null = none (ADR 0257). Changing it does not touch verification.
     * @return a {@link EmailAddress}
     */
    @jakarta.annotation.Nullable
    public EmailAddress getDefaultReplyTo() {
        return this.backingStore.get("defaultReplyTo");
    }
    /**
     * Gets the discardedAt property value. When the domain was deleted (discarded); null while it is kept. A deleted domain is no longer listed, is read-only, is never checked again and cannot be restored, but stays readable by id.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getDiscardedAt() {
        return this.backingStore.get("discardedAt");
    }
    /**
     * Gets the dkimRecord property value. The required DKIM TXT record
     * @return a {@link DnsRecord}
     */
    @jakarta.annotation.Nullable
    public DnsRecord getDkimRecord() {
        return this.backingStore.get("dkimRecord");
    }
    /**
     * Gets the dkimSelector property value. DKIM selector; the record host is &quot;&lt;selector&gt;._domainkey.&lt;domain&gt;&quot;
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDkimSelector() {
        return this.backingStore.get("dkimSelector");
    }
    /**
     * Gets the dmarcCheckedAt property value. When a DMARC lookup of the domain most recently answered, the record found or not (null = none has)
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getDmarcCheckedAt() {
        return this.backingStore.get("dmarcCheckedAt");
    }
    /**
     * Gets the dmarcFoundAt property value. When a lookup first found a DMARC record published for the domain, at the domain or a parentof it (the DNS tree walk of RFC 9989) (null = the last lookup found none, or none has answered).The domain is bulk-ready while it is set (ADR 0012); it never gates sending.
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getDmarcFoundAt() {
        return this.backingStore.get("dmarcFoundAt");
    }
    /**
     * Gets the dmarcRecord property value. The suggested DMARC TXT record (advisory bulk-readiness signal)
     * @return a {@link DnsRecord}
     */
    @jakarta.annotation.Nullable
    public DnsRecord getDmarcRecord() {
        return this.backingStore.get("dmarcRecord");
    }
    /**
     * Gets the domain property value. The authenticated domain, e.g. &quot;mail.acme.com&quot;
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDomain() {
        return this.backingStore.get("domain");
    }
    /**
     * Gets the envelopes property value. The envelope of each email Integration of the Workspace, the Test inbox excepted, in the orderof their ids (ADR 0184). SPF is checked on the envelope, not on the Sending domain, so thedomain has no SPF record of its own; it never gates sending.
     * @return a {@link java.util.List<SendingDomainEnvelope>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SendingDomainEnvelope> getEnvelopes() {
        return this.backingStore.get("envelopes");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(16);
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("defaultReplyTo", (n) -> { this.setDefaultReplyTo(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("discardedAt", (n) -> { this.setDiscardedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("dkimRecord", (n) -> { this.setDkimRecord(n.getObjectValue(DnsRecord::createFromDiscriminatorValue)); });
        deserializerMap.put("dkimSelector", (n) -> { this.setDkimSelector(n.getStringValue()); });
        deserializerMap.put("dmarcCheckedAt", (n) -> { this.setDmarcCheckedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("dmarcFoundAt", (n) -> { this.setDmarcFoundAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("dmarcRecord", (n) -> { this.setDmarcRecord(n.getObjectValue(DnsRecord::createFromDiscriminatorValue)); });
        deserializerMap.put("domain", (n) -> { this.setDomain(n.getStringValue()); });
        deserializerMap.put("envelopes", (n) -> { this.setEnvelopes(n.getCollectionOfObjectValues(SendingDomainEnvelope::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("lastCheckedAt", (n) -> { this.setLastCheckedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("verificationLostAt", (n) -> { this.setVerificationLostAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("verified", (n) -> { this.setVerified(n.getBooleanValue()); });
        deserializerMap.put("verifiedAt", (n) -> { this.setVerifiedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the lastCheckedAt property value. When the DNS record was most recently checked (null = never)
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getLastCheckedAt() {
        return this.backingStore.get("lastCheckedAt");
    }
    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
        return this.backingStore.get("updatedAt");
    }
    /**
     * Gets the verificationLostAt property value. When a re-check most recently found the verified DKIM DNS gone (null = not lost: never verified, or verified again since)
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getVerificationLostAt() {
        return this.backingStore.get("verificationLostAt");
    }
    /**
     * Gets the verified property value. Whether the domain is verified now: its DNS record was found
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getVerified() {
        return this.backingStore.get("verified");
    }
    /**
     * Gets the verifiedAt property value. When the domain most recently became verified (null = it has not been, or the resource has dropped the moment)
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getVerifiedAt() {
        return this.backingStore.get("verifiedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("defaultReplyTo", this.getDefaultReplyTo());
        writer.writeObjectValue("discardedAt", this.getDiscardedAt());
        writer.writeObjectValue("dkimRecord", this.getDkimRecord());
        writer.writeStringValue("dkimSelector", this.getDkimSelector());
        writer.writeObjectValue("dmarcCheckedAt", this.getDmarcCheckedAt());
        writer.writeObjectValue("dmarcFoundAt", this.getDmarcFoundAt());
        writer.writeObjectValue("dmarcRecord", this.getDmarcRecord());
        writer.writeStringValue("domain", this.getDomain());
        writer.writeCollectionOfObjectValues("envelopes", this.getEnvelopes());
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("lastCheckedAt", this.getLastCheckedAt());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
        writer.writeObjectValue("verificationLostAt", this.getVerificationLostAt());
        writer.writeBooleanValue("verified", this.getVerified());
        writer.writeObjectValue("verifiedAt", this.getVerifiedAt());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the defaultReplyTo property value. The default `Reply-To` every email from the domain carries unless the message names its own; null = none (ADR 0257). Changing it does not touch verification.
     * @param value Value to set for the defaultReplyTo property.
     */
    public void setDefaultReplyTo(@jakarta.annotation.Nullable final EmailAddress value) {
        this.backingStore.set("defaultReplyTo", value);
    }
    /**
     * Sets the discardedAt property value. When the domain was deleted (discarded); null while it is kept. A deleted domain is no longer listed, is read-only, is never checked again and cannot be restored, but stays readable by id.
     * @param value Value to set for the discardedAt property.
     */
    public void setDiscardedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("discardedAt", value);
    }
    /**
     * Sets the dkimRecord property value. The required DKIM TXT record
     * @param value Value to set for the dkimRecord property.
     */
    public void setDkimRecord(@jakarta.annotation.Nullable final DnsRecord value) {
        this.backingStore.set("dkimRecord", value);
    }
    /**
     * Sets the dkimSelector property value. DKIM selector; the record host is &quot;&lt;selector&gt;._domainkey.&lt;domain&gt;&quot;
     * @param value Value to set for the dkimSelector property.
     */
    public void setDkimSelector(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("dkimSelector", value);
    }
    /**
     * Sets the dmarcCheckedAt property value. When a DMARC lookup of the domain most recently answered, the record found or not (null = none has)
     * @param value Value to set for the dmarcCheckedAt property.
     */
    public void setDmarcCheckedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("dmarcCheckedAt", value);
    }
    /**
     * Sets the dmarcFoundAt property value. When a lookup first found a DMARC record published for the domain, at the domain or a parentof it (the DNS tree walk of RFC 9989) (null = the last lookup found none, or none has answered).The domain is bulk-ready while it is set (ADR 0012); it never gates sending.
     * @param value Value to set for the dmarcFoundAt property.
     */
    public void setDmarcFoundAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("dmarcFoundAt", value);
    }
    /**
     * Sets the dmarcRecord property value. The suggested DMARC TXT record (advisory bulk-readiness signal)
     * @param value Value to set for the dmarcRecord property.
     */
    public void setDmarcRecord(@jakarta.annotation.Nullable final DnsRecord value) {
        this.backingStore.set("dmarcRecord", value);
    }
    /**
     * Sets the domain property value. The authenticated domain, e.g. &quot;mail.acme.com&quot;
     * @param value Value to set for the domain property.
     */
    public void setDomain(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("domain", value);
    }
    /**
     * Sets the envelopes property value. The envelope of each email Integration of the Workspace, the Test inbox excepted, in the orderof their ids (ADR 0184). SPF is checked on the envelope, not on the Sending domain, so thedomain has no SPF record of its own; it never gates sending.
     * @param value Value to set for the envelopes property.
     */
    public void setEnvelopes(@jakarta.annotation.Nullable final java.util.List<SendingDomainEnvelope> value) {
        this.backingStore.set("envelopes", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the lastCheckedAt property value. When the DNS record was most recently checked (null = never)
     * @param value Value to set for the lastCheckedAt property.
     */
    public void setLastCheckedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("lastCheckedAt", value);
    }
    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
    /**
     * Sets the verificationLostAt property value. When a re-check most recently found the verified DKIM DNS gone (null = not lost: never verified, or verified again since)
     * @param value Value to set for the verificationLostAt property.
     */
    public void setVerificationLostAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("verificationLostAt", value);
    }
    /**
     * Sets the verified property value. Whether the domain is verified now: its DNS record was found
     * @param value Value to set for the verified property.
     */
    public void setVerified(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("verified", value);
    }
    /**
     * Sets the verifiedAt property value. When the domain most recently became verified (null = it has not been, or the resource has dropped the moment)
     * @param value Value to set for the verifiedAt property.
     */
    public void setVerifiedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("verifiedAt", value);
    }
}
