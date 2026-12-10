<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The credential an audited change was made with, which tells an agent from a person
*/
class AuditCredential implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AuditCredential and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AuditCredential
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AuditCredential {
        return new AuditCredential();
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
     * Gets the clientHost property value. The host of an Agent connection client's id, known only when that id is the URL of a Client ID Metadata Document; null for a dynamically registered client and any other credential
     * @return AuditCredential_clientHost|null
    */
    public function getClientHost(): ?AuditCredential_clientHost {
        $val = $this->getBackingStore()->get('clientHost');
        if (is_null($val) || $val instanceof AuditCredential_clientHost) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clientHost'");
    }

    /**
     * Gets the clientName property value. An Agent connection's client name, as the client declared it when the entry was written; null for any other credential
     * @return AuditCredential_clientName|null
    */
    public function getClientName(): ?AuditCredential_clientName {
        $val = $this->getBackingStore()->get('clientName');
        if (is_null($val) || $val instanceof AuditCredential_clientName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clientName'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'clientHost' => fn(ParseNode $n) => $o->setClientHost($n->getObjectValue([AuditCredential_clientHost::class, 'createFromDiscriminatorValue'])),
            'clientName' => fn(ParseNode $n) => $o->setClientName($n->getObjectValue([AuditCredential_clientName::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AuditCredentialKind::class)),
            'tokenId' => fn(ParseNode $n) => $o->setTokenId($n->getObjectValue([AuditCredential_tokenId::class, 'createFromDiscriminatorValue'])),
            'tokenName' => fn(ParseNode $n) => $o->setTokenName($n->getObjectValue([AuditCredential_tokenName::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. What the actor acted with; a Personal token and an Agent connection act as their User
     * @return AuditCredentialKind|null
    */
    public function getKind(): ?AuditCredentialKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AuditCredentialKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the tokenId property value. The token's id; null for a session
     * @return AuditCredential_tokenId|null
    */
    public function getTokenId(): ?AuditCredential_tokenId {
        $val = $this->getBackingStore()->get('tokenId');
        if (is_null($val) || $val instanceof AuditCredential_tokenId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tokenId'");
    }

    /**
     * Gets the tokenName property value. Name snapshot of the token taken when the entry was written; null for a session
     * @return AuditCredential_tokenName|null
    */
    public function getTokenName(): ?AuditCredential_tokenName {
        $val = $this->getBackingStore()->get('tokenName');
        if (is_null($val) || $val instanceof AuditCredential_tokenName) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tokenName'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('clientHost', $this->getClientHost());
        $writer->writeObjectValue('clientName', $this->getClientName());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('tokenId', $this->getTokenId());
        $writer->writeObjectValue('tokenName', $this->getTokenName());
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
     * Sets the clientHost property value. The host of an Agent connection client's id, known only when that id is the URL of a Client ID Metadata Document; null for a dynamically registered client and any other credential
     * @param AuditCredential_clientHost|null $value Value to set for the clientHost property.
    */
    public function setClientHost(?AuditCredential_clientHost $value): void {
        $this->getBackingStore()->set('clientHost', $value);
    }

    /**
     * Sets the clientName property value. An Agent connection's client name, as the client declared it when the entry was written; null for any other credential
     * @param AuditCredential_clientName|null $value Value to set for the clientName property.
    */
    public function setClientName(?AuditCredential_clientName $value): void {
        $this->getBackingStore()->set('clientName', $value);
    }

    /**
     * Sets the kind property value. What the actor acted with; a Personal token and an Agent connection act as their User
     * @param AuditCredentialKind|null $value Value to set for the kind property.
    */
    public function setKind(?AuditCredentialKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the tokenId property value. The token's id; null for a session
     * @param AuditCredential_tokenId|null $value Value to set for the tokenId property.
    */
    public function setTokenId(?AuditCredential_tokenId $value): void {
        $this->getBackingStore()->set('tokenId', $value);
    }

    /**
     * Sets the tokenName property value. Name snapshot of the token taken when the entry was written; null for a session
     * @param AuditCredential_tokenName|null $value Value to set for the tokenName property.
    */
    public function setTokenName(?AuditCredential_tokenName $value): void {
        $this->getBackingStore()->set('tokenName', $value);
    }

}
