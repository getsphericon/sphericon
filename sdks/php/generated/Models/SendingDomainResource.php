<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Sending domain (ADR 0010). sphericon generates the DKIM keypair; the caller publishes theDKIM TXT record. The private key is never returned. `verified` is re-checked in thebackground: the domain loses it (`verificationLostAt`) if the DNS record disappears. Its`verifiedAt` is kept after a loss: `verified` means a `verifiedAt` and no `verificationLostAt`since.
*/
class SendingDomainResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingDomainResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingDomainResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingDomainResource {
        return new SendingDomainResource();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the defaultReplyTo property value. The default `Reply-To` every email from the domain carries unless the message names its own; null = none (ADR 0257). Changing it does not touch verification.
     * @return EmailAddress|null
    */
    public function getDefaultReplyTo(): ?EmailAddress {
        $val = $this->getBackingStore()->get('defaultReplyTo');
        if (is_null($val) || $val instanceof EmailAddress) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'defaultReplyTo'");
    }

    /**
     * Gets the discardedAt property value. When the domain was deleted (discarded); null while it is kept. A deleted domain is no longer listed, is read-only, is never checked again and cannot be restored, but stays readable by id.
     * @return Timestamp|null
    */
    public function getDiscardedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('discardedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'discardedAt'");
    }

    /**
     * Gets the dkimRecord property value. The required DKIM TXT record
     * @return DnsRecord|null
    */
    public function getDkimRecord(): ?DnsRecord {
        $val = $this->getBackingStore()->get('dkimRecord');
        if (is_null($val) || $val instanceof DnsRecord) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dkimRecord'");
    }

    /**
     * Gets the dkimSelector property value. DKIM selector; the record host is "<selector>._domainkey.<domain>"
     * @return string|null
    */
    public function getDkimSelector(): ?string {
        $val = $this->getBackingStore()->get('dkimSelector');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dkimSelector'");
    }

    /**
     * Gets the dmarcCheckedAt property value. When a DMARC lookup of the domain most recently answered, the record found or not (null = none has)
     * @return Timestamp|null
    */
    public function getDmarcCheckedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('dmarcCheckedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dmarcCheckedAt'");
    }

    /**
     * Gets the dmarcFoundAt property value. When a lookup first found a DMARC record published for the domain, at the domain or a parentof it (the DNS tree walk of RFC 9989) (null = the last lookup found none, or none has answered).The domain is bulk-ready while it is set (ADR 0012); it never gates sending.
     * @return Timestamp|null
    */
    public function getDmarcFoundAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('dmarcFoundAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dmarcFoundAt'");
    }

    /**
     * Gets the dmarcRecord property value. The suggested DMARC TXT record (advisory bulk-readiness signal)
     * @return DnsRecord|null
    */
    public function getDmarcRecord(): ?DnsRecord {
        $val = $this->getBackingStore()->get('dmarcRecord');
        if (is_null($val) || $val instanceof DnsRecord) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dmarcRecord'");
    }

    /**
     * Gets the domain property value. The authenticated domain, e.g. "mail.acme.com"
     * @return string|null
    */
    public function getDomain(): ?string {
        $val = $this->getBackingStore()->get('domain');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'domain'");
    }

    /**
     * Gets the envelopes property value. The envelope of each email Integration of the Workspace, the Test inbox excepted, in the orderof their ids (ADR 0184). SPF is checked on the envelope, not on the Sending domain, so thedomain has no SPF record of its own; it never gates sending.
     * @return array<SendingDomainEnvelope>|null
    */
    public function getEnvelopes(): ?array {
        $val = $this->getBackingStore()->get('envelopes');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SendingDomainEnvelope::class);
            /** @var array<SendingDomainEnvelope>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'envelopes'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'defaultReplyTo' => fn(ParseNode $n) => $o->setDefaultReplyTo($n->getObjectValue([EmailAddress::class, 'createFromDiscriminatorValue'])),
            'discardedAt' => fn(ParseNode $n) => $o->setDiscardedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'dkimRecord' => fn(ParseNode $n) => $o->setDkimRecord($n->getObjectValue([DnsRecord::class, 'createFromDiscriminatorValue'])),
            'dkimSelector' => fn(ParseNode $n) => $o->setDkimSelector($n->getStringValue()),
            'dmarcCheckedAt' => fn(ParseNode $n) => $o->setDmarcCheckedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'dmarcFoundAt' => fn(ParseNode $n) => $o->setDmarcFoundAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'dmarcRecord' => fn(ParseNode $n) => $o->setDmarcRecord($n->getObjectValue([DnsRecord::class, 'createFromDiscriminatorValue'])),
            'domain' => fn(ParseNode $n) => $o->setDomain($n->getStringValue()),
            'envelopes' => fn(ParseNode $n) => $o->setEnvelopes($n->getCollectionOfObjectValues([SendingDomainEnvelope::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'lastCheckedAt' => fn(ParseNode $n) => $o->setLastCheckedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
            'verificationLostAt' => fn(ParseNode $n) => $o->setVerificationLostAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'verified' => fn(ParseNode $n) => $o->setVerified($n->getBooleanValue()),
            'verifiedAt' => fn(ParseNode $n) => $o->setVerifiedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the lastCheckedAt property value. When the DNS record was most recently checked (null = never)
     * @return Timestamp|null
    */
    public function getLastCheckedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('lastCheckedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastCheckedAt'");
    }

    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return DateTime|null
    */
    public function getUpdatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Gets the verificationLostAt property value. When a re-check most recently found the verified DKIM DNS gone (null = not lost: never verified, or verified again since)
     * @return Timestamp|null
    */
    public function getVerificationLostAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('verificationLostAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'verificationLostAt'");
    }

    /**
     * Gets the verified property value. Whether the domain is verified now: its DNS record was found
     * @return bool|null
    */
    public function getVerified(): ?bool {
        $val = $this->getBackingStore()->get('verified');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'verified'");
    }

    /**
     * Gets the verifiedAt property value. When the domain most recently became verified (null = it has not been, or the resource has dropped the moment)
     * @return Timestamp|null
    */
    public function getVerifiedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('verifiedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'verifiedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('defaultReplyTo', $this->getDefaultReplyTo());
        $writer->writeObjectValue('discardedAt', $this->getDiscardedAt());
        $writer->writeObjectValue('dkimRecord', $this->getDkimRecord());
        $writer->writeStringValue('dkimSelector', $this->getDkimSelector());
        $writer->writeObjectValue('dmarcCheckedAt', $this->getDmarcCheckedAt());
        $writer->writeObjectValue('dmarcFoundAt', $this->getDmarcFoundAt());
        $writer->writeObjectValue('dmarcRecord', $this->getDmarcRecord());
        $writer->writeStringValue('domain', $this->getDomain());
        $writer->writeCollectionOfObjectValues('envelopes', $this->getEnvelopes());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('lastCheckedAt', $this->getLastCheckedAt());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
        $writer->writeObjectValue('verificationLostAt', $this->getVerificationLostAt());
        $writer->writeBooleanValue('verified', $this->getVerified());
        $writer->writeObjectValue('verifiedAt', $this->getVerifiedAt());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the defaultReplyTo property value. The default `Reply-To` every email from the domain carries unless the message names its own; null = none (ADR 0257). Changing it does not touch verification.
     * @param EmailAddress|null $value Value to set for the defaultReplyTo property.
    */
    public function setDefaultReplyTo(?EmailAddress $value): void {
        $this->getBackingStore()->set('defaultReplyTo', $value);
    }

    /**
     * Sets the discardedAt property value. When the domain was deleted (discarded); null while it is kept. A deleted domain is no longer listed, is read-only, is never checked again and cannot be restored, but stays readable by id.
     * @param Timestamp|null $value Value to set for the discardedAt property.
    */
    public function setDiscardedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('discardedAt', $value);
    }

    /**
     * Sets the dkimRecord property value. The required DKIM TXT record
     * @param DnsRecord|null $value Value to set for the dkimRecord property.
    */
    public function setDkimRecord(?DnsRecord $value): void {
        $this->getBackingStore()->set('dkimRecord', $value);
    }

    /**
     * Sets the dkimSelector property value. DKIM selector; the record host is "<selector>._domainkey.<domain>"
     * @param string|null $value Value to set for the dkimSelector property.
    */
    public function setDkimSelector(?string $value): void {
        $this->getBackingStore()->set('dkimSelector', $value);
    }

    /**
     * Sets the dmarcCheckedAt property value. When a DMARC lookup of the domain most recently answered, the record found or not (null = none has)
     * @param Timestamp|null $value Value to set for the dmarcCheckedAt property.
    */
    public function setDmarcCheckedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('dmarcCheckedAt', $value);
    }

    /**
     * Sets the dmarcFoundAt property value. When a lookup first found a DMARC record published for the domain, at the domain or a parentof it (the DNS tree walk of RFC 9989) (null = the last lookup found none, or none has answered).The domain is bulk-ready while it is set (ADR 0012); it never gates sending.
     * @param Timestamp|null $value Value to set for the dmarcFoundAt property.
    */
    public function setDmarcFoundAt(?Timestamp $value): void {
        $this->getBackingStore()->set('dmarcFoundAt', $value);
    }

    /**
     * Sets the dmarcRecord property value. The suggested DMARC TXT record (advisory bulk-readiness signal)
     * @param DnsRecord|null $value Value to set for the dmarcRecord property.
    */
    public function setDmarcRecord(?DnsRecord $value): void {
        $this->getBackingStore()->set('dmarcRecord', $value);
    }

    /**
     * Sets the domain property value. The authenticated domain, e.g. "mail.acme.com"
     * @param string|null $value Value to set for the domain property.
    */
    public function setDomain(?string $value): void {
        $this->getBackingStore()->set('domain', $value);
    }

    /**
     * Sets the envelopes property value. The envelope of each email Integration of the Workspace, the Test inbox excepted, in the orderof their ids (ADR 0184). SPF is checked on the envelope, not on the Sending domain, so thedomain has no SPF record of its own; it never gates sending.
     * @param array<SendingDomainEnvelope>|null $value Value to set for the envelopes property.
    */
    public function setEnvelopes(?array $value): void {
        $this->getBackingStore()->set('envelopes', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the lastCheckedAt property value. When the DNS record was most recently checked (null = never)
     * @param Timestamp|null $value Value to set for the lastCheckedAt property.
    */
    public function setLastCheckedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('lastCheckedAt', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

    /**
     * Sets the verificationLostAt property value. When a re-check most recently found the verified DKIM DNS gone (null = not lost: never verified, or verified again since)
     * @param Timestamp|null $value Value to set for the verificationLostAt property.
    */
    public function setVerificationLostAt(?Timestamp $value): void {
        $this->getBackingStore()->set('verificationLostAt', $value);
    }

    /**
     * Sets the verified property value. Whether the domain is verified now: its DNS record was found
     * @param bool|null $value Value to set for the verified property.
    */
    public function setVerified(?bool $value): void {
        $this->getBackingStore()->set('verified', $value);
    }

    /**
     * Sets the verifiedAt property value. When the domain most recently became verified (null = it has not been, or the resource has dropped the moment)
     * @param Timestamp|null $value Value to set for the verifiedAt property.
    */
    public function setVerifiedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('verifiedAt', $value);
    }

}
