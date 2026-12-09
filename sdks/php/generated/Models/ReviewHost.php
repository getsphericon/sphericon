<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A host a message reaches or an HTTP call is made to, or a link whose host is decided per recipient (ADR 0132)
*/
class ReviewHost implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ReviewHost and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ReviewHost
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ReviewHost {
        return new ReviewHost();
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
     * Gets the new property value. Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient
     * @return bool|null
    */
    public function getEscapedNew(): ?bool {
        $val = $this->getBackingStore()->get('escapedNew');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'escapedNew'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'new' => fn(ParseNode $n) => $o->setEscapedNew($n->getBooleanValue()),
            'host' => fn(ParseNode $n) => $o->setHost($n->getStringValue()),
            'url' => fn(ParseNode $n) => $o->setUrl($n->getStringValue()),
            'uses' => fn(ParseNode $n) => $o->setUses($n->getCollectionOfEnumValues(HostUse::class)),
        ];
    }

    /**
     * Gets the host property value. The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient
     * @return string|null
    */
    public function getHost(): ?string {
        $val = $this->getBackingStore()->get('host');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'host'");
    }

    /**
     * Gets the url property value. The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host
     * @return string|null
    */
    public function getUrl(): ?string {
        $val = $this->getBackingStore()->get('url');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'url'");
    }

    /**
     * Gets the uses property value. What uses the host: a link, an image, an HTTP call, or several of them
     * @return array<HostUse>|null
    */
    public function getUses(): ?array {
        $val = $this->getBackingStore()->get('uses');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, HostUse::class);
            /** @var array<HostUse>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'uses'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('new', $this->getEscapedNew());
        $writer->writeStringValue('host', $this->getHost());
        $writer->writeStringValue('url', $this->getUrl());
        $writer->writeCollectionOfEnumValues('uses', $this->getUses());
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
     * Sets the new property value. Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient
     * @param bool|null $value Value to set for the new property.
    */
    public function setEscapedNew(?bool $value): void {
        $this->getBackingStore()->set('escapedNew', $value);
    }

    /**
     * Sets the host property value. The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient
     * @param string|null $value Value to set for the host property.
    */
    public function setHost(?string $value): void {
        $this->getBackingStore()->set('host', $value);
    }

    /**
     * Sets the url property value. The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host
     * @param string|null $value Value to set for the url property.
    */
    public function setUrl(?string $value): void {
        $this->getBackingStore()->set('url', $value);
    }

    /**
     * Sets the uses property value. What uses the host: a link, an image, an HTTP call, or several of them
     * @param array<HostUse>|null $value Value to set for the uses property.
    */
    public function setUses(?array $value): void {
        $this->getBackingStore()->set('uses', $value);
    }

}
